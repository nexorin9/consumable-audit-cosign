package engine

import (
	"encoding/json"
	"fmt"
	"os"

	"consumable-audit-cosign/src/data"
)

// AttributionResult holds the result of attribution for a single record
type AttributionResult struct {
	DeptID         string       `json:"dept_id"`
	Period         string       `json:"period"`
	ItemCode       string       `json:"item_code"`
	ItemName       string       `json:"item_name"`
	HisQty         float64      `json:"his_qty"`
	HrpQty         float64      `json:"hrp_qty"`
	DeptQty        float64      `json:"dept_qty"`
	HisHrpDiff     float64      `json:"his_hrp_diff"`
	HisDeptDiff    float64      `json:"his_dept_diff"`
	HrpDeptDiff    float64      `json:"hrp_dept_diff"`
	DiffCategory   DiffCategory `json:"diff_category"`
	CategoryReason string       `json:"category_reason"`
	CategoryConfidence float64  `json:"category_confidence"`
	AuditStatus    string       `json:"audit_status"` // PENDING, CONFIRMED, REJECTED
	DeptExplanation string      `json:"dept_explanation,omitempty"`
}

// AttributionSummary holds summary statistics for attribution results
type AttributionSummary struct {
	TotalRecords     int            `json:"total_records"`
	CategoryCounts   map[DiffCategory]int `json:"category_counts"`
	TotalDifference  float64        `json:"total_difference"`
	ByDepartment     map[string]int `json:"by_department"`
}

// Attributor integrates reconciler and categorizer for batch attribution
type Attributor struct {
	reconciler *Reconciler
	categorizer *Categorizer
	dsl        *RuleDSL
}

// NewAttributor creates a new Attributor with default components
func NewAttributor() *Attributor {
	return &Attributor{
		reconciler: NewReconciler(nil),
		categorizer: NewCategorizer(),
		dsl:        NewRuleDSL(),
	}
}

// NewAttributorWithDSL creates a new Attributor with custom rule DSL
func NewAttributorWithDSL(dsl *RuleDSL) *Attributor {
	return &Attributor{
		reconciler: NewReconciler(nil),
		categorizer: NewCategorizer(),
		dsl:        dsl,
	}
}

// AttributeBatch performs attribution on a batch of three-way records
func (a *Attributor) AttributeBatch(records []ThreeWayRecord) []AttributionResult {
	results := make([]AttributionResult, len(records))

	for i, rec := range records {
		// Get categorization result from DSL (which falls back to categorizer)
		catResult := a.dsl.Evaluate(rec)

		// Compute differences
		hisHrpDiff, hisDeptDiff, hrpDeptDiff := rec.GetDifference()

		results[i] = AttributionResult{
			DeptID:         rec.DeptID,
			Period:         rec.Period,
			ItemCode:       rec.ItemCode,
			ItemName:       rec.ItemName,
			HisQty:         rec.HisQty,
			HrpQty:         rec.HrpQty,
			DeptQty:        rec.DeptQty,
			HisHrpDiff:     hisHrpDiff,
			HisDeptDiff:    hisDeptDiff,
			HrpDeptDiff:    hrpDeptDiff,
			DiffCategory:   catResult.Category,
			CategoryReason: catResult.Reason,
			CategoryConfidence: catResult.Confidence,
			AuditStatus:    "PENDING",
		}
	}

	return results
}

// AttributeFromRecords performs full attribution from three data channels
func (a *Attributor) AttributeFromRecords(hisRecords, hrpRecords, deptRecords []data.Record) []AttributionResult {
	// Reconcile the three channels
	reconcileResult := a.reconciler.Reconcile(hisRecords, hrpRecords, deptRecords)

	// Perform attribution on reconciled records
	return a.AttributeBatch(reconcileResult.Records)
}

// GetSummary generates a summary of attribution results
func (a *Attributor) GetSummary(results []AttributionResult) AttributionSummary {
	summary := AttributionSummary{
		CategoryCounts: make(map[DiffCategory]int),
		ByDepartment:   make(map[string]int),
	}

	summary.TotalRecords = len(results)

	for _, r := range results {
		summary.CategoryCounts[r.DiffCategory]++
		summary.ByDepartment[r.DeptID]++

		// Add to total difference (absolute values)
		summary.TotalDifference += abs(r.HisHrpDiff) + abs(r.HisDeptDiff) + abs(r.HrpDeptDiff)
	}

	return summary
}

// ExportToJSON exports attribution results to a JSON file
func (a *Attributor) ExportToJSON(results []AttributionResult, path string) error {
	data, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal results: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ExportSummaryToJSON exports attribution summary to a JSON file
func (a *Attributor) ExportSummaryToJSON(summary AttributionSummary, path string) error {
	data, err := json.MarshalIndent(summary, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal summary: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// FilterByCategory filters results by category
func (a *Attributor) FilterByCategory(results []AttributionResult, category DiffCategory) []AttributionResult {
	var filtered []AttributionResult
	for _, r := range results {
		if r.DiffCategory == category {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// FilterByDept filters results by department
func (a *Attributor) FilterByDept(results []AttributionResult, deptID string) []AttributionResult {
	var filtered []AttributionResult
	for _, r := range results {
		if r.DeptID == deptID {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// FilterByPeriod filters results by period
func (a *Attributor) FilterByPeriod(results []AttributionResult, period string) []AttributionResult {
	var filtered []AttributionResult
	for _, r := range results {
		if r.Period == period {
			filtered = append(filtered, r)
		}
	}
	return filtered
}

// UpdateAuditStatus updates the audit status of a specific record
func (a *Attributor) UpdateAuditStatus(results []AttributionResult, deptID, itemCode, period string, status string) {
	for i := range results {
		if results[i].DeptID == deptID && results[i].ItemCode == itemCode && results[i].Period == period {
			results[i].AuditStatus = status
			return
		}
	}
}

// SetDeptExplanation sets the department explanation for a specific record
func (a *Attributor) SetDeptExplanation(results []AttributionResult, deptID, itemCode, period string, explanation string) {
	for i := range results {
		if results[i].DeptID == deptID && results[i].ItemCode == itemCode && results[i].Period == period {
			results[i].DeptExplanation = explanation
			return
		}
	}
}

// GetPendingCount returns count of records with PENDING audit status
func (a *Attributor) GetPendingCount(results []AttributionResult) int {
	count := 0
	for _, r := range results {
		if r.AuditStatus == "PENDING" {
			count++
		}
	}
	return count
}

// GetConfirmedCount returns count of records with CONFIRMED audit status
func (a *Attributor) GetConfirmedCount(results []AttributionResult) int {
	count := 0
	for _, r := range results {
		if r.AuditStatus == "CONFIRMED" {
			count++
		}
	}
	return count
}

// GetRejectedCount returns count of records with REJECTED audit status
func (a *Attributor) GetRejectedCount(results []AttributionResult) int {
	count := 0
	for _, r := range results {
		if r.AuditStatus == "REJECTED" {
			count++
		}
	}
	return count
}