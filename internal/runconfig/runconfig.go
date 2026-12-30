// Package runconfig 解析流水线运行参数定义并组装 StartPipelineRun 的 params。
package runconfig

import (
	"encoding/json"
	"strings"
)

type ParamDef struct {
	Key           string   `json:"key"`
	Description   string   `json:"description"`
	Value         string   `json:"value,omitempty"`
	DefaultValue  string   `json:"defaultValue,omitempty"`
	Encrypted     bool     `json:"encrypted,omitempty"`
	RunningConfig bool     `json:"runningConfig"`
	Type          string   `json:"type,omitempty"`
	OptionType    string   `json:"optionType,omitempty"`
	MetaData      string   `json:"metaData,omitempty"`
	Options       []string `json:"options,omitempty"`
}

type settingsFile struct {
	GlobalParams []ParamDef `json:"globalParams"`
}

// ParseSettings 解析 GetPipeline 返回的 pipelineConfig.settings（JSON 字符串）中的 globalParams。
func ParseSettings(settingsJSON string) []ParamDef {
	if strings.TrimSpace(settingsJSON) == "" {
		return []ParamDef{}
	}
	var sf settingsFile
	if err := json.Unmarshal([]byte(settingsJSON), &sf); err != nil {
		return []ParamDef{}
	}
	for i := range sf.GlobalParams {
		p := &sf.GlobalParams[i]
		if p.Type == "multiple" && strings.TrimSpace(p.MetaData) != "" {
			var arr []string
			if json.Unmarshal([]byte(p.MetaData), &arr) == nil {
				p.Options = arr
			}
		}
	}
	return sf.GlobalParams
}

// RunningParams 返回运行时可配置（runningConfig=true）的参数。
func RunningParams(defs []ParamDef) []ParamDef {
	out := []ParamDef{}
	for _, p := range defs {
		if p.RunningConfig {
			out = append(out, p)
		}
	}
	return out
}

// RunInvocation 对应 StartPipelineRun 的 params（只填非空字段）。
type RunInvocation struct {
	Envs                     map[string]string `json:"envs,omitempty"`
	RunningBranchs           map[string]string `json:"runningBranchs,omitempty"`
	RunningTags              map[string]string `json:"runningTags,omitempty"`
	BranchModeBranchs        []string          `json:"branchModeBranchs,omitempty"`
	RunningPipelineArtifacts map[string]string `json:"runningPipelineArtifacts,omitempty"`
	RunningAcrArtifacts      map[string]string `json:"runningAcrArtifacts,omitempty"`
	RunningPackagesArtifacts map[string]string `json:"runningPackagesArtifacts,omitempty"`
	Comment                  string            `json:"comment,omitempty"`
}

func (r RunInvocation) JSON() (string, error) {
	b, err := json.Marshal(r)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
