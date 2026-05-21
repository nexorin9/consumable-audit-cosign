package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"consumable-audit-cosign/src/data"
	"consumable-audit-cosign/src/engine"
)

const (
	ExitCodeSuccess          = 0
	ExitCodeParseError       = 1
	ExitCodeValidationError  = 2
	ExitCodeMappingError     = 3
	ExitCodeReconcileError   = 4
	ExitCodeExportError      = 5
	ExitCodeUnknownError     = 99
)

var (
	hisCSVPath    string
	hrpCSVPath   string
	deptCSVPath   string
	mapperCSVPath string
	outputJSONPath string
	showHelp      bool
)

func parseArgs() {
	flag.StringVar(&hisCSVPath, "his-csv", "", "HIS consumption CSV file path")
	flag.StringVar(&hrpCSVPath, "hrp-csv", "", "HRP output CSV file path")
	flag.StringVar(&deptCSVPath, "dept-csv", "", "Department stock CSV file path")
	flag.StringVar(&mapperCSVPath, "mapper-csv", "", "Item code mapping CSV file path")
	flag.StringVar(&outputJSONPath, "output-json", "output/attribution_result.json", "Output JSON file path")
	flag.BoolVar(&showHelp, "help", false, "Show help information")
	flag.BoolVar(&showHelp, "h", false, "Show help information (shorthand)")
	flag.Parse()
}

func printHelp() {
	fmt.Print(`科室耗材消耗审计与会签流转系统 - 三向数据归因引擎

用法:
  audit [选项]

选项:
  --his-csv <path>      HIS消费记录CSV文件路径
  --hrp-csv <path>      HRP出库记录CSV文件路径
  --dept-csv <path>     二级库实耗记录CSV文件路径
  --mapper-csv <path>   物资编码映射表CSV文件路径
  --output-json <path>   输出JSON文件路径 (默认: output/attribution_result.json)
  --help, -h            显示帮助信息

示例:
  audit --his-csv data/his_consume_sample.csv \
        --hrp-csv data/hrp_out_sample.csv \
        --dept-csv data/dept_stock_sample.csv \
        --mapper-csv data/mapper_sample.csv \
        --output-json output/attribution_result.json

CSV文件格式:
  HIS/HRP/二级库CSV应包含以下列:
    - dept_id: 科室ID
    - period: 期间 (YYYY-MM格式)
    - item_code: 物资编码
    - qty: 数量 (HIS用his_qty, HRP用hrp_qty, 二级库用dept_qty)

  映射表CSV应包含以下列:
    - his_code,hrp_code,dept_code,std_code,std_name,category
`)
}

func validateArgs() error {
	if hisCSVPath == "" {
		return fmt.Errorf("缺少HIS CSV文件路径参数 (--his-csv)")
	}
	if hrpCSVPath == "" {
		return fmt.Errorf("缺少HRP CSV文件路径参数 (--hrp-csv)")
	}
	if deptCSVPath == "" {
		return fmt.Errorf("缺少二级库CSV文件路径参数 (--dept-csv)")
	}
	if mapperCSVPath == "" {
		return fmt.Errorf("缺少映射表CSV文件路径参数 (--mapper-csv)")
	}
	return nil
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func createOutputDir(outputPath string) error {
	dir := filepath.Dir(outputPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return fmt.Errorf("创建输出目录失败: %w", err)
		}
	}
	return nil
}

func main() {
	parseArgs()

	if showHelp {
		printHelp()
		os.Exit(ExitCodeSuccess)
	}

	if err := validateArgs(); err != nil {
		fmt.Fprintf(os.Stderr, "参数错误: %v\n", err)
		fmt.Fprintf(os.Stderr, "使用 --help 查看帮助信息\n")
		os.Exit(ExitCodeParseError)
	}

	// Validate file existence
	if !fileExists(hisCSVPath) {
		fmt.Fprintf(os.Stderr, "错误: HIS CSV文件不存在: %s\n", hisCSVPath)
		os.Exit(ExitCodeParseError)
	}
	if !fileExists(hrpCSVPath) {
		fmt.Fprintf(os.Stderr, "错误: HRP CSV文件不存在: %s\n", hrpCSVPath)
		os.Exit(ExitCodeParseError)
	}
	if !fileExists(deptCSVPath) {
		fmt.Fprintf(os.Stderr, "错误: 二级库CSV文件不存在: %s\n", deptCSVPath)
		os.Exit(ExitCodeParseError)
	}
	if !fileExists(mapperCSVPath) {
		fmt.Fprintf(os.Stderr, "错误: 映射表CSV文件不存在: %s\n", mapperCSVPath)
		os.Exit(ExitCodeParseError)
	}

	// Ensure output directory exists
	if err := createOutputDir(outputJSONPath); err != nil {
		fmt.Fprintf(os.Stderr, "错误: %v\n", err)
		os.Exit(ExitCodeExportError)
	}

	// Parse HIS CSV
	fmt.Printf("正在解析HIS数据: %s\n", hisCSVPath)
	hisResult, err := data.ParseCSV(hisCSVPath, data.ChannelHIS)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析HIS CSV失败: %v\n", err)
		os.Exit(ExitCodeParseError)
	}
	fmt.Printf("  HIS: 成功解析 %d/%d 条记录\n", len(hisResult.Records), hisResult.TotalRows)
	if len(hisResult.Errors) > 0 {
		fmt.Printf("  HIS: 存在 %d 个解析错误\n", len(hisResult.Errors))
	}

	// Parse HRP CSV
	fmt.Printf("正在解析HRP数据: %s\n", hrpCSVPath)
	hrpResult, err := data.ParseCSV(hrpCSVPath, data.ChannelHRP)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析HRP CSV失败: %v\n", err)
		os.Exit(ExitCodeParseError)
	}
	fmt.Printf("  HRP: 成功解析 %d/%d 条记录\n", len(hrpResult.Records), hrpResult.TotalRows)
	if len(hrpResult.Errors) > 0 {
		fmt.Printf("  HRP: 存在 %d 个解析错误\n", len(hrpResult.Errors))
	}

	// Parse Department CSV
	fmt.Printf("正在解析二级库数据: %s\n", deptCSVPath)
	deptResult, err := data.ParseCSV(deptCSVPath, data.ChannelDept)
	if err != nil {
		fmt.Fprintf(os.Stderr, "解析二级库CSV失败: %v\n", err)
		os.Exit(ExitCodeParseError)
	}
	fmt.Printf("  二级库: 成功解析 %d/%d 条记录\n", len(deptResult.Records), deptResult.TotalRows)
	if len(deptResult.Errors) > 0 {
		fmt.Printf("  二级库: 存在 %d 个解析错误\n", len(deptResult.Errors))
	}

	// Load mapping table
	fmt.Printf("正在加载映射表: %s\n", mapperCSVPath)
	mapper := data.NewMappingTable()
	if err := mapper.LoadFromCSV(mapperCSVPath); err != nil {
		fmt.Fprintf(os.Stderr, "加载映射表失败: %v\n", err)
		os.Exit(ExitCodeMappingError)
	}
	stats := mapper.GetStats()
	fmt.Printf("  映射表: HIS=%d, HRP=%d, 二级库=%d, 标准编码=%d\n",
		stats.HisCount, stats.HrpCount, stats.DeptCount, stats.StdCodeCount)

	// Validate data - convert to pointer slices for validation
	fmt.Println("正在进行数据校验...")
	hisPtrs := make([]*data.Record, len(hisResult.Records))
	hrpPtrs := make([]*data.Record, len(hrpResult.Records))
	deptPtrs := make([]*data.Record, len(deptResult.Records))
	for i := range hisResult.Records {
		hisPtrs[i] = &hisResult.Records[i]
	}
	for i := range hrpResult.Records {
		hrpPtrs[i] = &hrpResult.Records[i]
	}
	for i := range deptResult.Records {
		deptPtrs[i] = &deptResult.Records[i]
	}
	cvr := data.ValidateThreeWayConsistency(hisPtrs, hrpPtrs, deptPtrs)
	fmt.Printf("  交叉校验: %d 条记录对齐, %d 条部分缺失\n", len(cvr.AlignedRecords), len(cvr.PartialRecords))
	if cvr.MissingHisCount > 0 {
		fmt.Printf("    HIS缺失: %d 条\n", cvr.MissingHisCount)
	}
	if cvr.MissingHrpCount > 0 {
		fmt.Printf("    HRP缺失: %d 条\n", cvr.MissingHrpCount)
	}
	if cvr.MissingDeptCount > 0 {
		fmt.Printf("    二级库缺失: %d 条\n", cvr.MissingDeptCount)
	}

	// Run reconciliation and attribution
	fmt.Println("正在执行三向归因...")
	attributor := engine.NewAttributor()
	results := attributor.AttributeFromRecords(hisResult.Records, hrpResult.Records, deptResult.Records)
	fmt.Printf("  归因完成: 共 %d 条记录\n", len(results))

	// Generate summary
	summary := attributor.GetSummary(results)
	categoryCounts := make(map[string]int)
	for cat, count := range summary.CategoryCounts {
		categoryCounts[string(cat)] = count
	}
	summaryJSON, _ := json.MarshalIndent(categoryCounts, "", "  ")
	fmt.Printf("  分类统计: %s\n", summaryJSON)

	// Export results
	fmt.Printf("正在导出结果到: %s\n", outputJSONPath)
	if err := attributor.ExportToJSON(results, outputJSONPath); err != nil {
		fmt.Fprintf(os.Stderr, "导出JSON失败: %v\n", err)
		os.Exit(ExitCodeExportError)
	}

	// Export summary
	summaryPath := filepath.Join(filepath.Dir(outputJSONPath), "attribution_summary.json")
	if err := attributor.ExportSummaryToJSON(summary, summaryPath); err != nil {
		fmt.Fprintf(os.Stderr, "导出摘要JSON失败: %v\n", err)
		os.Exit(ExitCodeExportError)
	}

	fmt.Println("归因完成!")
	fmt.Printf("  结果文件: %s\n", outputJSONPath)
	fmt.Printf("  摘要文件: %s\n", summaryPath)
	fmt.Printf("  总记录数: %d\n", summary.TotalRecords)
	fmt.Printf("  差异总额: %.2f\n", summary.TotalDifference)

	os.Exit(ExitCodeSuccess)
}
