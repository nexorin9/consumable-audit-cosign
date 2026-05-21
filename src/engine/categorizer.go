package engine

// DiffCategory represents the category of difference
type DiffCategory string

const (
	CategoryConsumedNotUsed   DiffCategory = "领用未消耗" // HIS > HRP && HIS > DEPT
	CategoryBillingNotOut     DiffCategory = "计费未出库" // HIS > HRP && HIS ≈ DEPT
	CategoryReturnNotProcessed DiffCategory = "退库未处理" // HIS < HRP
	CategoryStocktakeDiff     DiffCategory = "盘点差异"   // |HIS - DEPT| > threshold
	CategoryNormal            DiffCategory = "正常"       // No significant difference
	CategoryInsufficientData   DiffCategory = "数据不足"   // Cannot categorize due to missing data
)

// CategoryResult holds the categorization result
type CategoryResult struct {
	Category   DiffCategory
	Confidence float64 // 0.0 - 1.0
	Reason     string
}

// ThresholdConfig holds threshold settings for categorization
type ThresholdConfig struct {
	StocktakeThreshold float64 // Default 5% of HIS qty
	ApproxEqualMargin  float64 // Margin for "approximately equal" comparison
}

// DefaultThresholdConfig returns the default threshold configuration
func DefaultThresholdConfig() ThresholdConfig {
	return ThresholdConfig{
		StocktakeThreshold: 5.0, // 5 units absolute threshold
		ApproxEqualMargin: 2.0,  // Within 2 units considered "approximately equal"
	}
}

// Categorizer categorizes three-way difference records
type Categorizer struct {
	threshold ThresholdConfig
}

// NewCategorizer creates a new Categorizer with default thresholds
func NewCategorizer() *Categorizer {
	return &Categorizer{
		threshold: DefaultThresholdConfig(),
	}
}

// NewCategorizerWithConfig creates a new Categorizer with custom thresholds
func NewCategorizerWithConfig(config ThresholdConfig) *Categorizer {
	return &Categorizer{threshold: config}
}

// Categorize determines the difference category for a three-way record
func (c *Categorizer) Categorize(record ThreeWayRecord) CategoryResult {
	// Check if we have sufficient data
	if !c.hasSufficientData(record) {
		return CategoryResult{
			Category:   CategoryInsufficientData,
			Confidence: 0.0,
			Reason:     "数据不足，无法分类",
		}
	}

	hisHrpDiff := record.HisQty - record.HrpQty
	hisDeptDiff := record.HisQty - record.DeptQty

	// Rule 1: HIS < HRP -> 退库未处理 (return not processed)
	if hisHrpDiff < -c.threshold.ApproxEqualMargin {
		return CategoryResult{
			Category:   CategoryReturnNotProcessed,
			Confidence: 1.0,
			Reason:     "HIS计费量小于HRP出库量，存在退库未及时处理",
		}
	}

	// Rule 2: HIS > HRP && HIS > DEPT -> 领用未消耗 (consumed but not used)
	if hisHrpDiff > c.threshold.ApproxEqualMargin && hisDeptDiff > c.threshold.StocktakeThreshold {
		return CategoryResult{
			Category:   CategoryConsumedNotUsed,
			Confidence: 1.0,
			Reason:     "HIS计费量大于二级库实耗量，存在领用未消耗情况",
		}
	}

	// Rule 3: HIS > HRP && HIS ≈ DEPT -> 计费未出库 (billing without outbound)
	if hisHrpDiff > c.threshold.ApproxEqualMargin && hisDeptDiff <= c.threshold.StocktakeThreshold {
		// HIS > HRP but HIS ≈ DEPT means HRP is the issue
		return CategoryResult{
			Category:   CategoryBillingNotOut,
			Confidence: 0.9,
			Reason:     "HIS计费量大于HRP出库量，但与二级库实耗接近，可能存在计费未实际出库",
		}
	}

	// Rule 4: |HIS - DEPT| > threshold -> 盘点差异 (stocktake difference)
	if abs(hisDeptDiff) > c.threshold.StocktakeThreshold {
		return CategoryResult{
			Category:   CategoryStocktakeDiff,
			Confidence: 0.85,
			Reason:     "HIS计费量与二级库实耗量差异超过阈值，可能存在盘点差异",
		}
	}

	// Default: Normal (no significant difference)
	return CategoryResult{
		Category:   CategoryNormal,
		Confidence: 1.0,
		Reason:     "三向数据一致，无显著差异",
	}
}

// hasSufficientData checks if record has enough data to categorize
func (c *Categorizer) hasSufficientData(record ThreeWayRecord) bool {
	// Need at least HIS and DEPT to categorize
	return record.HisQty > 0 || record.DeptQty > 0
}

// CategorizeBatch categorizes multiple records
func (c *Categorizer) CategorizeBatch(records []ThreeWayRecord) []CategoryResult {
	results := make([]CategoryResult, len(records))
	for i, rec := range records {
		results[i] = c.Categorize(rec)
	}
	return results
}

// GetCategorySummary returns a summary count of categories
func (c *Categorizer) GetCategorySummary(results []CategoryResult) map[DiffCategory]int {
	summary := make(map[DiffCategory]int)
	for _, r := range results {
		summary[r.Category]++
	}
	return summary
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}