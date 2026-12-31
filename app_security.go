package main

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
)

const (
	passwordIterations = 200000
	passwordSaltBytes  = 16
	passwordMinLength  = 8
	autoLockMinutes    = 10
)

// SecurityStatus 描述本地主密码与锁屏状态。
type SecurityStatus struct {
	HasMasterPassword bool `json:"hasMasterPassword"`
	Locked            bool `json:"locked"`
	AutoLockMinutes   int  `json:"autoLockMinutes"`
}

func (a *App) initSecurity() {
	a.secMu.Lock()
	defer a.secMu.Unlock()
	if a.db == nil {
		return
	}
	settings, err := a.db.GetSecuritySettings()
	if err == nil && settings != nil {
		a.locked = true
	}
}

func (a *App) requireUnlocked() error {
	a.secMu.Lock()
	locked := a.locked
	a.secMu.Unlock()
	if locked {
		return errors.New("应用已锁定，请先输入主密码解锁")
	}
	return nil
}

func derivePasswordHash(password, saltHex string, iterations int) (string, error) {
	salt, err := hex.DecodeString(saltHex)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(pbkdf2SHA256([]byte(password), salt, iterations, 32)), nil
}

// pbkdf2SHA256 实现 PBKDF2-HMAC-SHA256（兼容 Go 1.23，无额外依赖）。
func pbkdf2SHA256(password, salt []byte, iter, keyLen int) []byte {
	prf := hmac.New(sha256.New, password)
	hashLen := prf.Size()
	blocks := (keyLen + hashLen - 1) / hashLen
	var counter [4]byte
	dk := make([]byte, 0, blocks*hashLen)
	for block := 1; block <= blocks; block++ {
		prf.Reset()
		prf.Write(salt)
		counter[0], counter[1], counter[2], counter[3] = byte(block>>24), byte(block>>16), byte(block>>8), byte(block)
		prf.Write(counter[:])
		u := prf.Sum(nil)
		t := append([]byte(nil), u...)
		for n := 2; n <= iter; n++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for i := range t {
				t[i] ^= u[i]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func newPasswordSalt() (string, error) {
	buf := make([]byte, passwordSaltBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func checkPassword(password string, settings *struct {
	PasswordHash string
	Salt         string
	Iterations   int
}) (bool, error) {
	if settings == nil || settings.Iterations <= 0 {
		return false, nil
	}
	hash, err := derivePasswordHash(password, settings.Salt, settings.Iterations)
	if err != nil {
		return false, err
	}
	return subtle.ConstantTimeCompare([]byte(hash), []byte(settings.PasswordHash)) == 1, nil
}

func (a *App) securitySettings() (*struct {
	PasswordHash string
	Salt         string
	Iterations   int
}, error) {
	if a.db == nil {
		return nil, errors.New("本地数据库不可用")
	}
	s, err := a.db.GetSecuritySettings()
	if err != nil || s == nil {
		return nil, err
	}
	return &struct {
		PasswordHash string
		Salt         string
		Iterations   int
	}{s.PasswordHash, s.Salt, s.Iterations}, nil
}

// GetSecurityStatus 返回主密码设置与当前锁定状态。
func (a *App) GetSecurityStatus() (*SecurityStatus, error) {
	settings, err := a.securitySettings()
	if err != nil {
		return nil, err
	}
	a.secMu.Lock()
	locked := a.locked
	a.secMu.Unlock()
	return &SecurityStatus{
		HasMasterPassword: settings != nil,
		Locked:            locked,
		AutoLockMinutes:   autoLockMinutes,
	}, nil
}

// SetMasterPassword 首次设置或修改主密码（修改需验证当前密码）。
func (a *App) SetMasterPassword(current, newPassword string) error {
	if len([]rune(newPassword)) < passwordMinLength {
		return fmt.Errorf("主密码至少 %d 位", passwordMinLength)
	}
	settings, err := a.securitySettings()
	if err != nil {
		return err
	}
	if settings != nil {
		if err := a.requireUnlocked(); err != nil {
			return err
		}
		ok, err := checkPassword(current, settings)
		if err != nil {
			return err
		}
		if !ok {
			return errors.New("当前主密码错误")
		}
	}
	salt, err := newPasswordSalt()
	if err != nil {
		return err
	}
	hash, err := derivePasswordHash(newPassword, salt, passwordIterations)
	if err != nil {
		return err
	}
	if err := a.db.SaveSecuritySettings(hash, salt, passwordIterations); err != nil {
		return err
	}
	a.secMu.Lock()
	a.locked = false
	a.secMu.Unlock()
	return nil
}

// VerifyMasterPassword 校验主密码，成功后解锁。
func (a *App) VerifyMasterPassword(password string) (bool, error) {
	settings, err := a.securitySettings()
	if err != nil {
		return false, err
	}
	ok, err := checkPassword(password, settings)
	if err != nil || !ok {
		return false, err
	}
	a.secMu.Lock()
	a.locked = false
	a.secMu.Unlock()
	return true, nil
}

// ClearMasterPassword 验证主密码后关闭锁屏并清除本地哈希。
func (a *App) ClearMasterPassword(password string) error {
	settings, err := a.securitySettings()
	if err != nil {
		return err
	}
	if settings == nil {
		return nil
	}
	ok, err := checkPassword(password, settings)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("主密码错误")
	}
	if err := a.db.DeleteSecuritySettings(); err != nil {
		return err
	}
	a.secMu.Lock()
	a.locked = false
	a.secMu.Unlock()
	return nil
}

// Lock 锁定应用并回收正在运行的本地终端与命令子进程。
func (a *App) Lock() error {
	settings, err := a.securitySettings()
	if err != nil {
		return err
	}
	if settings == nil {
		return errors.New("请先设置主密码")
	}
	a.secMu.Lock()
	a.locked = true
	a.secMu.Unlock()
	a.termMu.Lock()
	term := a.term
	a.termMu.Unlock()
	if term != nil {
		term.CloseAll()
	}
	a.cmdMu.Lock()
	cmds := a.cmds
	a.cmdMu.Unlock()
	if cmds != nil {
		cmds.CloseAll()
	}
	return nil
}
