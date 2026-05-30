package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"
)

const rulesFile = "rules.json"
const checksFile = "checks.json"

type Rule struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Category  string `json:"category"`
	Severity  string `json:"severity"`
	CreatedAt string `json:"created_at"`
}

type CheckRecord struct {
	ID         string `json:"id"`
	DB         string `json:"db"`
	Table      string `json:"table"`
	RuleName   string `json:"rule_name"`
	Result     string `json:"result"`
	Notes      string `json:"notes"`
	CheckedAt  string `json:"checked_at"`
}

var validSeverities = map[string]bool{"error": true, "warning": true, "info": true}
var validResults = map[string]bool{"pass": true, "fail": true, "skip": true}

func loadJSON(filename string, v interface{}) error {
	data, err := os.ReadFile(filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, v)
}

func saveJSON(filename string, v interface{}) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)
}

func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}

func parseFlagValue(args []string, flag string) (string, bool) {
	prefix := "--" + flag + "="
	for _, arg := range args {
		if strings.HasPrefix(arg, prefix) {
			return strings.TrimPrefix(arg, prefix), true
		}
		if arg == "--"+flag {
			return "", false
		}
	}
	return "", false
}

func addRule(args []string) {
	name, ok := parseFlagValue(args, "name")
	if !ok || name == "" {
		fmt.Println("错误: 必须指定 --name")
		os.Exit(1)
	}
	category, ok := parseFlagValue(args, "category")
	if !ok || category == "" {
		fmt.Println("错误: 必须指定 --category")
		os.Exit(1)
	}
	severity, ok := parseFlagValue(args, "severity")
	if !ok || severity == "" {
		fmt.Println("错误: 必须指定 --severity")
		os.Exit(1)
	}
	severity = strings.ToLower(severity)
	if !validSeverities[severity] {
		fmt.Println("错误: severity 只能是 error/warning/info")
		os.Exit(1)
	}

	var rules []Rule
	if err := loadJSON(rulesFile, &rules); err != nil {
		fmt.Printf("错误: 读取规则文件失败 - %v\n", err)
		os.Exit(1)
	}

	for _, r := range rules {
		if r.Name == name {
			fmt.Printf("错误: 规则 '%s' 已存在\n", name)
			os.Exit(1)
		}
	}

	rule := Rule{
		ID:        generateID(),
		Name:      name,
		Category:  category,
		Severity:  severity,
		CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	rules = append(rules, rule)

	if err := saveJSON(rulesFile, rules); err != nil {
		fmt.Printf("错误: 保存规则文件失败 - %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ 规则已添加: [%s] %s (分类: %s, 严重程度: %s)\n", rule.ID, rule.Name, rule.Category, rule.Severity)
}

func recordCheck(args []string) {
	db, ok := parseFlagValue(args, "db")
	if !ok || db == "" {
		fmt.Println("错误: 必须指定 --db")
		os.Exit(1)
	}
	table, ok := parseFlagValue(args, "table")
	if !ok || table == "" {
		fmt.Println("错误: 必须指定 --table")
		os.Exit(1)
	}
	ruleName, ok := parseFlagValue(args, "rule")
	if !ok || ruleName == "" {
		fmt.Println("错误: 必须指定 --rule")
		os.Exit(1)
	}
	result, ok := parseFlagValue(args, "result")
	if !ok || result == "" {
		fmt.Println("错误: 必须指定 --result")
		os.Exit(1)
	}
	result = strings.ToLower(result)
	if !validResults[result] {
		fmt.Println("错误: result 只能是 pass/fail/skip")
		os.Exit(1)
	}
	notes, _ := parseFlagValue(args, "notes")

	var rules []Rule
	if err := loadJSON(rulesFile, &rules); err != nil {
		fmt.Printf("错误: 读取规则文件失败 - %v\n", err)
		os.Exit(1)
	}
	found := false
	for _, r := range rules {
		if r.Name == ruleName {
			found = true
			break
		}
	}
	if !found {
		fmt.Printf("错误: 规则 '%s' 不存在，请先添加规则\n", ruleName)
		os.Exit(1)
	}

	var checks []CheckRecord
	if err := loadJSON(checksFile, &checks); err != nil {
		fmt.Printf("错误: 读取检查记录文件失败 - %v\n", err)
		os.Exit(1)
	}

	record := CheckRecord{
		ID:        generateID(),
		DB:        db,
		Table:     table,
		RuleName:  ruleName,
		Result:    result,
		Notes:     notes,
		CheckedAt: time.Now().Format("2006-01-02 15:04:05"),
	}
	checks = append(checks, record)

	if err := saveJSON(checksFile, checks); err != nil {
		fmt.Printf("错误: 保存检查记录文件失败 - %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ 检查结果已记录: [%s] %s.%s - 规则: %s - 结果: %s\n", record.ID, record.DB, record.Table, record.RuleName, record.Result)
	if notes != "" {
		fmt.Printf("  备注: %s\n", notes)
	}
}

func report(args []string) {
	db, ok := parseFlagValue(args, "db")
	if !ok || db == "" {
		fmt.Println("错误: 必须指定 --db")
		os.Exit(1)
	}

	var rules []Rule
	if err := loadJSON(rulesFile, &rules); err != nil {
		fmt.Printf("错误: 读取规则文件失败 - %v\n", err)
		os.Exit(1)
	}

	var checks []CheckRecord
	if err := loadJSON(checksFile, &checks); err != nil {
		fmt.Printf("错误: 读取检查记录文件失败 - %v\n", err)
		os.Exit(1)
	}

	dbChecks := filterByDB(checks, db)
	if len(dbChecks) == 0 {
		fmt.Printf("数据库 '%s' 暂无检查记录\n", db)
		return
	}

	latestChecks := getLatestChecks(dbChecks)

	fmt.Printf("========== 数据库检查报告: %s ==========\n", db)
	fmt.Printf("生成时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))

	fmt.Printf("%-5s %-30s %-12s %-12s %-8s %-20s\n", "序号", "规则名称", "分类", "严重程度", "结果", "检查时间")
	fmt.Println(strings.Repeat("-", 90))

	i := 1
	for _, rule := range rules {
		rec, exists := latestChecks[rule.Name]
		if !exists {
			continue
		}
		resultDisplay := rec.Result
		switch rec.Result {
		case "pass":
			resultDisplay = "✓ PASS"
		case "fail":
			resultDisplay = "✗ FAIL"
		case "skip":
			resultDisplay = "⊘ SKIP"
		}
		fmt.Printf("%-5d %-30s %-12s %-12s %-8s %-20s\n", i, truncate(rule.Name, 28), truncate(rule.Category, 10), rule.Severity, resultDisplay, rec.CheckedAt)
		i++
	}

	fmt.Println()
	passCount, failCount, skipCount := 0, 0, 0
	for _, rec := range latestChecks {
		switch rec.Result {
		case "pass":
			passCount++
		case "fail":
			failCount++
		case "skip":
			skipCount++
		}
	}
	total := passCount + failCount + skipCount
	fmt.Printf("汇总: 共 %d 项检查 | ✓ 通过: %d | ✗ 失败: %d | ⊘ 跳过: %d\n", total, passCount, failCount, skipCount)
	if failCount > 0 {
		fmt.Println()
		fmt.Println("--- 失败项详情 ---")
		for _, rule := range rules {
			rec, exists := latestChecks[rule.Name]
			if !exists || rec.Result != "fail" {
				continue
			}
			fmt.Printf("  [%s] %s.%s - %s", rec.DB, rec.Table, rule.Name, rule.Severity)
			if rec.Notes != "" {
				fmt.Printf(" | 备注: %s", rec.Notes)
			}
			fmt.Println()
		}
	}
}

func filterByDB(checks []CheckRecord, db string) []CheckRecord {
	var result []CheckRecord
	for _, c := range checks {
		if c.DB == db {
			result = append(result, c)
		}
	}
	return result
}

func getLatestChecks(checks []CheckRecord) map[string]CheckRecord {
	latest := make(map[string]CheckRecord)
	latestTime := make(map[string]string)
	for _, c := range checks {
		if t, exists := latestTime[c.RuleName]; !exists || c.CheckedAt > t {
			latestTime[c.RuleName] = c.CheckedAt
			latest[c.RuleName] = c
		}
	}
	return latest
}

func truncate(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) > maxLen {
		return string(runes[:maxLen-2]) + ".."
	}
	return s
}

func stats() {
	var rules []Rule
	if err := loadJSON(rulesFile, &rules); err != nil {
		fmt.Printf("错误: 读取规则文件失败 - %v\n", err)
		os.Exit(1)
	}

	var checks []CheckRecord
	if err := loadJSON(checksFile, &checks); err != nil {
		fmt.Printf("错误: 读取检查记录文件失败 - %v\n", err)
		os.Exit(1)
	}

	if len(checks) == 0 {
		fmt.Println("暂无检查记录")
		return
	}

	ruleSeverity := make(map[string]string)
	for _, r := range rules {
		ruleSeverity[r.Name] = r.Severity
	}

	latestChecks := make(map[string]CheckRecord)
	latestTime := make(map[string]string)
	for _, c := range checks {
		if t, exists := latestTime[c.RuleName]; !exists || c.CheckedAt > t {
			latestTime[c.RuleName] = c.CheckedAt
			latestChecks[c.RuleName] = c
		}
	}

	sevStats := map[string]int{"error": 0, "warning": 0, "info": 0}
	totalFail := 0
	totalPass := 0
	totalSkip := 0

	for ruleName, rec := range latestChecks {
		if rec.Result == "fail" {
			totalFail++
			if sev, ok := ruleSeverity[ruleName]; ok {
				sevStats[sev]++
			}
		} else if rec.Result == "pass" {
			totalPass++
		} else if rec.Result == "skip" {
			totalSkip++
		}
	}

	fmt.Println("========== 检查统计 ==========")
	fmt.Printf("生成时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("总检查项: %d | ✓ 通过: %d | ✗ 失败: %d | ⊘ 跳过: %d\n\n", totalPass+totalFail+totalSkip, totalPass, totalFail, totalSkip)
	fmt.Println("--- 各严重程度失败数量 ---")

	order := []string{"error", "warning", "info"}
	labels := map[string]string{"error": "🔴 错误(error)", "warning": "🟡 警告(warning)", "info": "🔵 提示(info)"}
	for _, sev := range order {
		count := sevStats[sev]
		bar := strings.Repeat("█", count)
		if count == 0 {
			bar = "░"
		}
		fmt.Printf("  %-20s %3d  %s\n", labels[sev], count, bar)
	}

	if totalFail > 0 {
		fmt.Println()
		fmt.Println("--- 失败项明细 ---")
		for _, sev := range order {
			for ruleName, rec := range latestChecks {
				if rec.Result != "fail" {
					continue
				}
				if ruleSeverity[ruleName] != sev {
					continue
				}
				fmt.Printf("  [%s] %s.%s - %s", sev, rec.DB, rec.Table, ruleName)
				if rec.Notes != "" {
					fmt.Printf(" | 备注: %s", rec.Notes)
				}
				fmt.Println()
			}
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: go run main.go <command> [options]")
		fmt.Println()
		fmt.Println("命令:")
		fmt.Println("  add-rule      添加检查规则")
		fmt.Println("  record-check  记录一次检查结果")
		fmt.Println("  report        输出某数据库的检查报告")
		fmt.Println("  stats         各严重程度fail的数量统计")
		os.Exit(1)
	}

	command := os.Args[1]
	args := os.Args[2:]

	switch command {
	case "add-rule":
		addRule(args)
	case "record-check":
		recordCheck(args)
	case "report":
		report(args)
	case "stats":
		stats()
	default:
		fmt.Printf("未知命令: %s\n", command)
		fmt.Println("可用命令: add-rule, record-check, report, stats")
		os.Exit(1)
	}
}
