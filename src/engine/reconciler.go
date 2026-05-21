package engine

import (
	"consumable-audit-cosign/src/data"
)

// ThreeWayRecord holds aligned data from all three channels
type ThreeWayRecord struct {
	DeptID   string
	Period   string
	ItemCode string
	ItemName string
	HisQty   float64
	HrpQty   float64
	DeptQty  float64
	HisRec   *data.Record
	HrpRec   *data.Record
	DeptRec  *data.Record
}

// Reconciler performs three-way comparison of HIS/HRP/DEPT data
type Reconciler struct {
	mapper *data.MappingTable
}

// NewReconciler creates a new Reconciler with the given mapper
func NewReconciler(mapper *data.MappingTable) *Reconciler {
	return &Reconciler{mapper: mapper}
}

// ReconcileResult holds the result of three-way reconciliation
type ReconcileResult struct {
	Records      []ThreeWayRecord
	TotalCount   int
	MatchedCount int // All three channels have data
	PartialCount int // Some channels have data (at least one missing)
	MissingCount int // No data in any channel for key
}

// Reconcile aligns three data channels and computes differences
func (r *Reconciler) Reconcile(hisRecords []data.Record, hrpRecords []data.Record, deptRecords []data.Record) *ReconcileResult {
	// Build maps for each channel keyed by dept+item+period
	hisMap := buildHisMap(hisRecords)
	hrpMap := buildHrpMap(hrpRecords)
	deptMap := buildDeptMap(deptRecords)

	// Collect all unique keys
	allKeys := collectAllKeys(hisMap, hrpMap, deptMap)

	var records []ThreeWayRecord
	matched := 0
	partial := 0

	for key := range allKeys {
		hisRec, hisOk := hisMap[key]
		hrpRec, hrpOk := hrpMap[key]
		deptRec, deptOk := deptMap[key]

		rec := ThreeWayRecord{
			DeptID:   key.DeptID,
			Period:   key.Period,
			ItemCode: key.ItemCode,
		}

		if hisOk {
			rec.HisQty = hisRec.Qty
			rec.HisRec = hisRec
		}
		if hrpOk {
			rec.HrpQty = hrpRec.Qty
			rec.HrpRec = hrpRec
		}
		if deptOk {
			rec.DeptQty = deptRec.Qty
			rec.DeptRec = deptRec
		}

		records = append(records, rec)

		// Count match types
		presentCount := boolToInt(hisOk) + boolToInt(hrpOk) + boolToInt(deptOk)
		if presentCount == 3 {
			matched++
		} else if presentCount > 0 {
			partial++
		}
	}

	return &ReconcileResult{
		Records:      records,
		TotalCount:   len(records),
		MatchedCount: matched,
		PartialCount: partial,
		MissingCount: 0, // All keys have at least one record
	}
}

// buildHisMap creates a map of HIS records keyed by dept+item+period
func buildHisMap(records []data.Record) map[recordKey]*data.Record {
	result := make(map[recordKey]*data.Record)
	for i := range records {
		if records[i].Channel == data.ChannelHIS {
			key := recordKey{
				DeptID:   records[i].DeptID,
				Period:   records[i].Period,
				ItemCode: records[i].ItemCode,
			}
			result[key] = &records[i]
		}
	}
	return result
}

// buildHrpMap creates a map of HRP records keyed by dept+item+period
func buildHrpMap(records []data.Record) map[recordKey]*data.Record {
	result := make(map[recordKey]*data.Record)
	for i := range records {
		if records[i].Channel == data.ChannelHRP {
			key := recordKey{
				DeptID:   records[i].DeptID,
				Period:   records[i].Period,
				ItemCode: records[i].ItemCode,
			}
			result[key] = &records[i]
		}
	}
	return result
}

// buildDeptMap creates a map of DEPT records keyed by dept+item+period
func buildDeptMap(records []data.Record) map[recordKey]*data.Record {
	result := make(map[recordKey]*data.Record)
	for i := range records {
		if records[i].Channel == data.ChannelDept {
			key := recordKey{
				DeptID:   records[i].DeptID,
				Period:   records[i].Period,
				ItemCode: records[i].ItemCode,
			}
			result[key] = &records[i]
		}
	}
	return result
}

// recordKey is used as map key for alignment
type recordKey struct {
	DeptID   string
	Period   string
	ItemCode string
}

// collectAllKeys returns the union of all keys from three maps
func collectAllKeys(his map[recordKey]*data.Record, hrp map[recordKey]*data.Record, dept map[recordKey]*data.Record) map[recordKey]bool {
	result := make(map[recordKey]bool)
	for k := range his {
		result[k] = true
	}
	for k := range hrp {
		result[k] = true
	}
	for k := range dept {
		result[k] = true
	}
	return result
}

// boolToInt converts bool to int (true=1, false=0)
func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// GetDifference computes the three-way difference values for a record
func (r *ThreeWayRecord) GetDifference() (hisHrpDiff, hisDeptDiff, hrpDeptDiff float64) {
	hisHrpDiff = r.HisQty - r.HrpQty
	hisDeptDiff = r.HisQty - r.DeptQty
	hrpDeptDiff = r.HrpQty - r.DeptQty
	return
}