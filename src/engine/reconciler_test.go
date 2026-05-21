package engine

import (
	"consumable-audit-cosign/src/data"
	"testing"
)

func TestReconciler_Reconcile(t *testing.T) {
	mapper := data.NewMappingTable()

	// Create test data - all HIS records first
	allRecords := []data.Record{
		// HIS records
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 120},
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I002", Qty: 200},
		{Channel: data.ChannelHIS, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 80},
		// HRP records
		{Channel: data.ChannelHRP, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 115},
		{Channel: data.ChannelHRP, DeptID: "D001", Period: "2026-04", ItemCode: "I002", Qty: 200},
		{Channel: data.ChannelHRP, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 75},
		// DEPT records
		{Channel: data.ChannelDept, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
		{Channel: data.ChannelDept, DeptID: "D001", Period: "2026-04", ItemCode: "I002", Qty: 195},
		// D002 missing dept record
	}

	// Split into separate channel slices for reconciler
	var hisRecs, hrpRecs, deptRecs []data.Record
	for _, r := range allRecords {
		switch r.Channel {
		case data.ChannelHIS:
			hisRecs = append(hisRecs, r)
		case data.ChannelHRP:
			hrpRecs = append(hrpRecs, r)
		case data.ChannelDept:
			deptRecs = append(deptRecs, r)
		}
	}

	reconciler := NewReconciler(mapper)
	result := reconciler.Reconcile(hisRecs, hrpRecs, deptRecs)

	// Should have 3 records (2 depts x 2 items minus the missing D002-I002 pair, so actually 3: D001-I001, D001-I002, D002-I001)
	if result.TotalCount != 3 {
		t.Errorf("Expected 3 total records, got %d", result.TotalCount)
	}

	// D001-I001 and D001-I002 have all three
	if result.MatchedCount != 2 {
		t.Errorf("Expected 2 matched records, got %d", result.MatchedCount)
	}

	// D002-I001 is missing dept
	if result.PartialCount != 1 {
		t.Errorf("Expected 1 partial record, got %d", result.PartialCount)
	}
}

func TestReconciler_Reconcile_AllMatched(t *testing.T) {
	mapper := data.NewMappingTable()

	hisRecords := []data.Record{
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
	}
	hrpRecords := []data.Record{
		{Channel: data.ChannelHRP, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
	}
	deptRecords := []data.Record{
		{Channel: data.ChannelDept, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
	}

	reconciler := NewReconciler(mapper)
	result := reconciler.Reconcile(hisRecords, hrpRecords, deptRecords)

	if result.TotalCount != 1 {
		t.Errorf("Expected 1 total record, got %d", result.TotalCount)
	}

	if result.MatchedCount != 1 {
		t.Errorf("Expected 1 matched record, got %d", result.MatchedCount)
	}

	if result.PartialCount != 0 {
		t.Errorf("Expected 0 partial records, got %d", result.PartialCount)
	}
}

func TestReconciler_Reconcile_NoData(t *testing.T) {
	mapper := data.NewMappingTable()

	reconciler := NewReconciler(mapper)
	result := reconciler.Reconcile([]data.Record{}, []data.Record{}, []data.Record{})

	if result.TotalCount != 0 {
		t.Errorf("Expected 0 total records, got %d", result.TotalCount)
	}

	if result.MatchedCount != 0 {
		t.Errorf("Expected 0 matched records, got %d", result.MatchedCount)
	}
}

func TestThreeWayRecord_GetDifference(t *testing.T) {
	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  115,
		DeptQty: 100,
	}

	hisHrpDiff, hisDeptDiff, hrpDeptDiff := rec.GetDifference()

	if hisHrpDiff != 5 {
		t.Errorf("Expected hisHrpDiff=5, got %v", hisHrpDiff)
	}

	if hisDeptDiff != 20 {
		t.Errorf("Expected hisDeptDiff=20, got %v", hisDeptDiff)
	}

	if hrpDeptDiff != 15 {
		t.Errorf("Expected hrpDeptDiff=15, got %v", hrpDeptDiff)
	}
}

func TestThreeWayRecord_GetDifference_Negative(t *testing.T) {
	rec := ThreeWayRecord{
		HisQty:  80,
		HrpQty:  90,
		DeptQty: 85,
	}

	hisHrpDiff, _, _ := rec.GetDifference()

	if hisHrpDiff != -10 {
		t.Errorf("Expected hisHrpDiff=-10, got %v", hisHrpDiff)
	}
}

func TestReconciler_Reconcile_SameItemMultipleDepts(t *testing.T) {
	mapper := data.NewMappingTable()

	hisRecords := []data.Record{
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
		{Channel: data.ChannelHIS, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 200},
		{Channel: data.ChannelHIS, DeptID: "D003", Period: "2026-04", ItemCode: "I001", Qty: 150},
	}
	hrpRecords := []data.Record{
		{Channel: data.ChannelHRP, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
		{Channel: data.ChannelHRP, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 190},
		{Channel: data.ChannelHRP, DeptID: "D003", Period: "2026-04", ItemCode: "I001", Qty: 150},
	}
	deptRecords := []data.Record{
		{Channel: data.ChannelDept, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 95},
		{Channel: data.ChannelDept, DeptID: "D002", Period: "2026-04", ItemCode: "I001", Qty: 185},
		// D003 missing
	}

	reconciler := NewReconciler(mapper)
	result := reconciler.Reconcile(hisRecords, hrpRecords, deptRecords)

	if result.TotalCount != 3 {
		t.Errorf("Expected 3 total records, got %d", result.TotalCount)
	}

	// D001: all present, D002: all present, D003: partial (his+hrp only)
	if result.MatchedCount != 2 {
		t.Errorf("Expected 2 matched records, got %d", result.MatchedCount)
	}

	if result.PartialCount != 1 {
		t.Errorf("Expected 1 partial record, got %d", result.PartialCount)
	}

	// Verify D003 partial record has correct values
	for _, rec := range result.Records {
		if rec.DeptID == "D003" {
			if rec.HisQty != 150 {
				t.Errorf("D003 HisQty expected 150, got %v", rec.HisQty)
			}
			if rec.HrpQty != 150 {
				t.Errorf("D003 HrpQty expected 150, got %v", rec.HrpQty)
			}
			if rec.DeptQty != 0 {
				t.Errorf("D003 DeptQty expected 0 (missing), got %v", rec.DeptQty)
			}
		}
	}
}

func TestReconciler_Reconcile_EmptyChannels(t *testing.T) {
	mapper := data.NewMappingTable()

	// Only HIS has data
	hisRecords := []data.Record{
		{Channel: data.ChannelHIS, DeptID: "D001", Period: "2026-04", ItemCode: "I001", Qty: 100},
	}

	reconciler := NewReconciler(mapper)
	result := reconciler.Reconcile(hisRecords, []data.Record{}, []data.Record{})

	if result.TotalCount != 1 {
		t.Errorf("Expected 1 total record, got %d", result.TotalCount)
	}

	if result.MatchedCount != 0 {
		t.Errorf("Expected 0 matched records, got %d", result.MatchedCount)
	}

	if result.PartialCount != 1 {
		t.Errorf("Expected 1 partial record, got %d", result.PartialCount)
	}
}