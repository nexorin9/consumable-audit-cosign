package engine

import (
	"testing"
)

func TestCategorizer_Categorize_ConsumedNotUsed(t *testing.T) {
	c := NewCategorizer()

	// HIS > HRP && HIS > DEPT -> 领用未消耗
	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  115,
		DeptQty: 100,
	}

	result := c.Categorize(rec)

	if result.Category != CategoryConsumedNotUsed {
		t.Errorf("Expected category %s, got %s", CategoryConsumedNotUsed, result.Category)
	}
}

func TestCategorizer_Categorize_BillingNotOut(t *testing.T) {
	c := NewCategorizer()

	// HIS > HRP && HIS ≈ DEPT -> 计费未出库
	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  115,
		DeptQty: 119, // close to HIS, issue is HRP not DEPT
	}

	result := c.Categorize(rec)

	if result.Category != CategoryBillingNotOut {
		t.Errorf("Expected category %s, got %s", CategoryBillingNotOut, result.Category)
	}
}

func TestCategorizer_Categorize_ReturnNotProcessed(t *testing.T) {
	c := NewCategorizer()

	// HIS < HRP -> 退库未处理
	rec := ThreeWayRecord{
		HisQty:  80,
		HrpQty:  95,
		DeptQty: 85,
	}

	result := c.Categorize(rec)

	if result.Category != CategoryReturnNotProcessed {
		t.Errorf("Expected category %s, got %s", CategoryReturnNotProcessed, result.Category)
	}
}

func TestCategorizer_Categorize_StocktakeDiff(t *testing.T) {
	c := NewCategorizer()

	// |HIS - DEPT| > threshold -> 盘点差异
	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  120,
		DeptQty: 100, // diff of 20 > threshold of 5
	}

	result := c.Categorize(rec)

	if result.Category != CategoryStocktakeDiff {
		t.Errorf("Expected category %s, got %s", CategoryStocktakeDiff, result.Category)
	}
}

func TestCategorizer_Categorize_Normal(t *testing.T) {
	c := NewCategorizer()

	// No significant difference
	rec := ThreeWayRecord{
		HisQty:  100,
		HrpQty:  100,
		DeptQty: 99, // very close
	}

	result := c.Categorize(rec)

	if result.Category != CategoryNormal {
		t.Errorf("Expected category %s, got %s", CategoryNormal, result.Category)
	}
}

func TestCategorizer_Categorize_InsufficientData(t *testing.T) {
	c := NewCategorizer()

	// No data
	rec := ThreeWayRecord{
		HisQty:  0,
		HrpQty:  0,
		DeptQty: 0,
	}

	result := c.Categorize(rec)

	if result.Category != CategoryInsufficientData {
		t.Errorf("Expected category %s, got %s", CategoryInsufficientData, result.Category)
	}
}

func TestCategorizer_Categorize_ReturnNotProcessed_WithSmallDiff(t *testing.T) {
	c := NewCategorizer()

	// HIS slightly less than HRP (within margin) -> should NOT be return not processed
	rec := ThreeWayRecord{
		HisQty:  98, // within ApproxEqualMargin of 2 from 100
		HrpQty:  100,
		DeptQty: 95,
	}

	result := c.Categorize(rec)

	// This should not be categorized as return not processed since diff is small
	if result.Category == CategoryReturnNotProcessed {
		t.Errorf("Small difference should not be categorized as %s", CategoryReturnNotProcessed)
	}
}

func TestCategorizer_CategorizeBatch(t *testing.T) {
	c := NewCategorizer()

	records := []ThreeWayRecord{
		{HisQty: 120, HrpQty: 115, DeptQty: 100}, // 领用未消耗
		{HisQty: 100, HrpQty: 100, DeptQty: 99},  // 正常
		{HisQty: 80, HrpQty: 95, DeptQty: 85},    // 退库未处理
	}

	results := c.CategorizeBatch(records)

	if len(results) != 3 {
		t.Errorf("Expected 3 results, got %d", len(results))
	}

	if results[0].Category != CategoryConsumedNotUsed {
		t.Errorf("First should be 领用未消耗, got %s", results[0].Category)
	}

	if results[1].Category != CategoryNormal {
		t.Errorf("Second should be 正常, got %s", results[1].Category)
	}

	if results[2].Category != CategoryReturnNotProcessed {
		t.Errorf("Third should be 退库未处理, got %s", results[2].Category)
	}
}

func TestCategorizer_GetCategorySummary(t *testing.T) {
	c := NewCategorizer()

	results := []CategoryResult{
		{Category: CategoryConsumedNotUsed},
		{Category: CategoryConsumedNotUsed},
		{Category: CategoryNormal},
		{Category: CategoryReturnNotProcessed},
		{Category: CategoryNormal},
	}

	summary := c.GetCategorySummary(results)

	if summary[CategoryConsumedNotUsed] != 2 {
		t.Errorf("Expected 2 领用未消耗, got %d", summary[CategoryConsumedNotUsed])
	}

	if summary[CategoryNormal] != 2 {
		t.Errorf("Expected 2 正常, got %d", summary[CategoryNormal])
	}

	if summary[CategoryReturnNotProcessed] != 1 {
		t.Errorf("Expected 1 退库未处理, got %d", summary[CategoryReturnNotProcessed])
	}
}

func TestCategorizer_CustomThreshold(t *testing.T) {
	config := ThresholdConfig{
		StocktakeThreshold: 10.0,
		ApproxEqualMargin:  5.0,
	}
	c := NewCategorizerWithConfig(config)

	// With threshold 10, |HIS - DEPT| = 8 should NOT be stocktake diff
	rec := ThreeWayRecord{
		HisQty:  100,
		HrpQty:  100,
		DeptQty: 92, // diff = 8 < threshold 10
	}

	result := c.Categorize(rec)

	if result.Category == CategoryStocktakeDiff {
		t.Errorf("8 diff with threshold 10 should not be stocktake diff, got %s", result.Category)
	}
}

func TestAbs(t *testing.T) {
	if abs(-5) != 5 {
		t.Errorf("abs(-5) should be 5, got %v", abs(-5))
	}

	if abs(5) != 5 {
		t.Errorf("abs(5) should be 5, got %v", abs(5))
	}

	if abs(0) != 0 {
		t.Errorf("abs(0) should be 0, got %v", abs(0))
	}
}