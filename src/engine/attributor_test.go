package engine

import (
	"os"
	"testing"

	"consumable-audit-cosign/src/data"
)

func TestAttributor_AttributeBatch(t *testing.T) {
	attributor := NewAttributor()

	records := []ThreeWayRecord{
		{DeptID: "D001", Period: "2026-04", ItemCode: "I001", HisQty: 120, HrpQty: 115, DeptQty: 100},
		{DeptID: "D001", Period: "2026-04", ItemCode: "I002", HisQty: 100, HrpQty: 100, DeptQty: 98},
		{DeptID: "D002", Period: "2026-04", ItemCode: "I001", HisQty: 80, HrpQty: 95, DeptQty: 85},
	}

	results := attributor.AttributeBatch(records)

	if len(results) != 3 {
		t.Fatalf("Expected 3 results, got %d", len(results))
	}

	// First should be 领用未消耗 (his_hrp_diff=5>2, his_dept_diff=20>5)
	if results[0].DiffCategory != CategoryConsumedNotUsed {
		t.Errorf("First result expected %s, got %s", CategoryConsumedNotUsed, results[0].DiffCategory)
	}

	// Second should be 正常 (small diffs)
	if results[1].DiffCategory != CategoryNormal {
		t.Errorf("Second result expected %s, got %s", CategoryNormal, results[1].DiffCategory)
	}

	// Third should be 退库未处理 (his < hrp)
	if results[2].DiffCategory != CategoryReturnNotProcessed {
		t.Errorf("Third result expected %s, got %s", CategoryReturnNotProcessed, results[2].DiffCategory)
	}
}

func TestAttributor_AttributeFromRecords(t *testing.T) {
	attributor := NewAttributor()

	hisRecords := []data.Record{
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 120},
		{Channel: data.ChannelHIS, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 80},
	}
	hrpRecords := []data.Record{
		{Channel: data.ChannelHRP, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 115},
		{Channel: data.ChannelHRP, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 95},
	}
	deptRecords := []data.Record{
		{Channel: data.ChannelDept, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
		{Channel: data.ChannelDept, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 85},
	}

	results := attributor.AttributeFromRecords(hisRecords, hrpRecords, deptRecords)

	if len(results) != 2 {
		t.Fatalf("Expected 2 results, got %d", len(results))
	}

	// D001 should be 领用未消耗
	if results[0].DiffCategory != CategoryConsumedNotUsed {
		t.Errorf("D001 expected %s, got %s", CategoryConsumedNotUsed, results[0].DiffCategory)
	}

	// D002 should be 退库未处理
	if results[1].DiffCategory != CategoryReturnNotProcessed {
		t.Errorf("D002 expected %s, got %s", CategoryReturnNotProcessed, results[1].DiffCategory)
	}
}

func TestAttributor_GetSummary(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", DiffCategory: CategoryConsumedNotUsed, HisHrpDiff: 5, HisDeptDiff: 20, HrpDeptDiff: 15},
		{DeptID: "D001", DiffCategory: CategoryNormal, HisHrpDiff: 0, HisDeptDiff: 2, HrpDeptDiff: 2},
		{DeptID: "D002", DiffCategory: CategoryReturnNotProcessed, HisHrpDiff: -15, HisDeptDiff: -5, HrpDeptDiff: 10},
	}

	summary := attributor.GetSummary(results)

	if summary.TotalRecords != 3 {
		t.Errorf("Expected 3 total records, got %d", summary.TotalRecords)
	}

	if summary.CategoryCounts[CategoryConsumedNotUsed] != 1 {
		t.Errorf("Expected 1 consumed_not_used, got %d", summary.CategoryCounts[CategoryConsumedNotUsed])
	}

	if summary.CategoryCounts[CategoryNormal] != 1 {
		t.Errorf("Expected 1 normal, got %d", summary.CategoryCounts[CategoryNormal])
	}

	if summary.CategoryCounts[CategoryReturnNotProcessed] != 1 {
		t.Errorf("Expected 1 return_not_processed, got %d", summary.CategoryCounts[CategoryReturnNotProcessed])
	}

	if summary.ByDepartment["D001"] != 2 {
		t.Errorf("Expected D001 count 2, got %d", summary.ByDepartment["D001"])
	}

	if summary.ByDepartment["D002"] != 1 {
		t.Errorf("Expected D002 count 1, got %d", summary.ByDepartment["D002"])
	}

	// Total difference = |5|+|20|+|15| + |0|+|2|+|2| + |-15|+|-5|+|10| = 40 + 4 + 30 = 74
	expectedTotal := 74.0
	if summary.TotalDifference != expectedTotal {
		t.Errorf("Expected total difference %.2f, got %.2f", expectedTotal, summary.TotalDifference)
	}
}

func TestAttributor_ExportToJSON(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", Period: "2026-04", ItemCode: "I001", DiffCategory: CategoryNormal},
	}

	tmpFile, err := os.CreateTemp("", "attribution_test_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	err = attributor.ExportToJSON(results, tmpFile.Name())
	if err != nil {
		t.Fatalf("ExportToJSON failed: %v", err)
	}

	// Verify file content
	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	if len(data) == 0 {
		t.Error("Exported file is empty")
	}
}

func TestAttributor_FilterByCategory(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", DiffCategory: CategoryConsumedNotUsed},
		{DeptID: "D001", DiffCategory: CategoryNormal},
		{DeptID: "D002", DiffCategory: CategoryConsumedNotUsed},
	}

	filtered := attributor.FilterByCategory(results, CategoryConsumedNotUsed)

	if len(filtered) != 2 {
		t.Errorf("Expected 2 filtered results, got %d", len(filtered))
	}
}

func TestAttributor_FilterByDept(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", DiffCategory: CategoryConsumedNotUsed},
		{DeptID: "D001", DiffCategory: CategoryNormal},
		{DeptID: "D002", DiffCategory: CategoryConsumedNotUsed},
	}

	filtered := attributor.FilterByDept(results, "D001")

	if len(filtered) != 2 {
		t.Errorf("Expected 2 filtered results, got %d", len(filtered))
	}
}

func TestAttributor_FilterByPeriod(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", Period: "2026-04", DiffCategory: CategoryConsumedNotUsed},
		{DeptID: "D001", Period: "2026-05", DiffCategory: CategoryNormal},
		{DeptID: "D002", Period: "2026-04", DiffCategory: CategoryConsumedNotUsed},
	}

	filtered := attributor.FilterByPeriod(results, "2026-04")

	if len(filtered) != 2 {
		t.Errorf("Expected 2 filtered results, got %d", len(filtered))
	}
}

func TestAttributor_UpdateAuditStatus(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", Period: "2026-04", ItemCode: "I001", AuditStatus: "PENDING"},
		{DeptID: "D001", Period: "2026-04", ItemCode: "I002", AuditStatus: "PENDING"},
	}

	attributor.UpdateAuditStatus(results, "D001", "I001", "2026-04", "CONFIRMED")

	if results[0].AuditStatus != "CONFIRMED" {
		t.Errorf("Expected audit status CONFIRMED, got %s", results[0].AuditStatus)
	}

	if results[1].AuditStatus != "PENDING" {
		t.Errorf("Expected audit status PENDING, got %s", results[1].AuditStatus)
	}
}

func TestAttributor_SetDeptExplanation(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{DeptID: "D001", Period: "2026-04", ItemCode: "I001", AuditStatus: "PENDING"},
	}

	attributor.SetDeptExplanation(results, "D001", "I001", "2026-04", "科室盘点发现多了")

	if results[0].DeptExplanation != "科室盘点发现多了" {
		t.Errorf("Expected explanation '科室盘点发现多了', got '%s'", results[0].DeptExplanation)
	}
}

func TestAttributor_GetPendingCount(t *testing.T) {
	attributor := NewAttributor()

	results := []AttributionResult{
		{AuditStatus: "PENDING"},
		{AuditStatus: "CONFIRMED"},
		{AuditStatus: "PENDING"},
		{AuditStatus: "REJECTED"},
	}

	if attributor.GetPendingCount(results) != 2 {
		t.Errorf("Expected 2 pending, got %d", attributor.GetPendingCount(results))
	}

	if attributor.GetConfirmedCount(results) != 1 {
		t.Errorf("Expected 1 confirmed, got %d", attributor.GetConfirmedCount(results))
	}

	if attributor.GetRejectedCount(results) != 1 {
		t.Errorf("Expected 1 rejected, got %d", attributor.GetRejectedCount(results))
	}
}