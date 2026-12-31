// Package report 提供本地报表导出（CSV 与公式注入防护）。
package report

import (
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SanitizeCell 清理单元格并防止 CSV 公式注入。
func SanitizeCell(v string) string {
	v = strings.ReplaceAll(v, "\r\n", " ")
	v = strings.ReplaceAll(v, "\n", " ")
	v = strings.ReplaceAll(v, "\r", " ")
	v = strings.TrimSpace(v)
	if v != "" {
		first := v[0]
		if first == '=' || first == '+' || first == '-' || first == '@' || first == '\t' {
			v = "'" + v
		}
	}
	return v
}

// WriteCSV 写入带 UTF-8 BOM 的 CSV 文件，所有单元格均经过安全转义。
func WriteCSV(path string, header []string, rows [][]string) (int, error) {
	if path == "" {
		return 0, fmt.Errorf("请选择导出路径")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return 0, err
	}
	f, err := os.Create(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	if _, err := f.WriteString("\xef\xbb\xbf"); err != nil {
		return 0, err
	}
	w := csv.NewWriter(f)
	write := func(cols []string) error {
		out := make([]string, len(cols))
		for i, c := range cols {
			out[i] = SanitizeCell(c)
		}
		return w.Write(out)
	}
	if err := write(header); err != nil {
		return 0, err
	}
	for _, row := range rows {
		if err := write(row); err != nil {
			return 0, err
		}
	}
	w.Flush()
	return len(rows), w.Error()
}
