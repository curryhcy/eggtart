package excel

import (
	"fmt"
	"io"

	"github.com/xuri/excelize/v2"
)

// ImportResult Excel 导入结果
type ImportResult struct {
	Headers   []string   // 表头
	DataRows  [][]string // 数据行（不包含表头）
	TotalRows int        // 总行数（不包含表头）
}

// ParseImportFile 解析导入文件
func ParseImportFile(reader io.Reader) (*ImportResult, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("打开 Excel 文件失败: %w", err)
	}

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return nil, fmt.Errorf("excel 文件为空")
	}

	rows, err := f.GetRows(sheets[0])
	if err != nil {
		return nil, fmt.Errorf("读取 excel 失败: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("excel 文件为空")
	}

	return &ImportResult{
		Headers:   rows[0],
		DataRows:  rows[1:],
		TotalRows: len(rows) - 1,
	}, nil
}

// ValidateHeaders 校验表头
func ValidateHeaders(headers []string, expectedHeaders []string) error {
	if len(headers) < len(expectedHeaders) {
		return fmt.Errorf("表头不一致，请按模板表头导入")
	}

	for i, expected := range expectedHeaders {
		if headers[i] != expected {
			return fmt.Errorf("表头不一致，请按模板表头导入")
		}
	}

	return nil
}

// ValidateRowCount 校验数据行数
func ValidateRowCount(rowCount, maxRows int) error {
	if rowCount > maxRows {
		return fmt.Errorf("导入数据超过%d行限制", maxRows)
	}
	return nil
}

// FailedRow 失败行数据
type FailedRow struct {
	RowNum       int    // 行号
	Username     string // 用户名
	Phone        string // 手机号
	FailedReason string // 失败原因
}

// GenerateFailedDataExcel 生成失败数据 Excel 文件(返回字节数组)
func GenerateFailedDataExcel(failedRows []FailedRow) ([]byte, error) {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Sheet1"
	// 表头
	headers := []string{"行号", "用户名", "手机号", "失败原因"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = f.SetCellValue(sheet, cell, h)
	}

	// 数据从第2行开始写入
	const dataStartRow = 2
	for i, row := range failedRows {
		r := i + dataStartRow
		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", r), row.RowNum)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", r), row.Username)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", r), row.Phone)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", r), row.FailedReason)
	}

	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, fmt.Errorf("生成 Excel 失败: %w", err)
	}
	return buf.Bytes(), nil
}
