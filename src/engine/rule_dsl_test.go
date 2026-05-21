package engine

import (
	"os"
	"testing"
)

func TestRuleDSL_Evaluate_ReturnNotProcessed(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  80,
		HrpQty:  95,
		DeptQty: 85,
	}

	result := dsl.Evaluate(rec)

	if result.Category != CategoryReturnNotProcessed {
		t.Errorf("Expected %s, got %s", CategoryReturnNotProcessed, result.Category)
	}
}

func TestRuleDSL_Evaluate_ConsumedNotUsed(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  115,
		DeptQty: 100,
	}

	result := dsl.Evaluate(rec)

	if result.Category != CategoryConsumedNotUsed {
		t.Errorf("Expected %s, got %s", CategoryConsumedNotUsed, result.Category)
	}
}

func TestRuleDSL_Evaluate_BillingNotOut(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  115,
		DeptQty: 118, // close to HIS
	}

	result := dsl.Evaluate(rec)

	if result.Category != CategoryBillingNotOut {
		t.Errorf("Expected %s, got %s", CategoryBillingNotOut, result.Category)
	}
}

func TestRuleDSL_Evaluate_StocktakeDiff(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  100,
		HrpQty:  100,
		DeptQty: 90, // diff > 5
	}

	result := dsl.Evaluate(rec)

	if result.Category != CategoryStocktakeDiff {
		t.Errorf("Expected %s, got %s", CategoryStocktakeDiff, result.Category)
	}
}

func TestRuleDSL_Evaluate_Normal(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  100,
		HrpQty:  100,
		DeptQty: 98,
	}

	result := dsl.Evaluate(rec)

	if result.Category != CategoryNormal {
		t.Errorf("Expected %s, got %s", CategoryNormal, result.Category)
	}
}

func TestRuleDSL_AddRule(t *testing.T) {
	dsl := NewRuleDSL()

	initialCount := len(dsl.GetRules())

	newRule := Rule{
		ID:          "custom_rule",
		Name:        "自定义规则",
		Category:    CategoryNormal,
		Priority:    10,
		Conditions:  []RuleCondition{{Field: "his_qty", Operator: ">", Value: 1000}},
		Description: "测试自定义规则",
	}

	dsl.AddRule(newRule)

	if len(dsl.GetRules()) != initialCount+1 {
		t.Errorf("Expected %d rules, got %d", initialCount+1, len(dsl.GetRules()))
	}
}

func TestRuleDSL_RemoveRule(t *testing.T) {
	dsl := NewRuleDSL()

	initialCount := len(dsl.GetRules())
	dsl.RemoveRule("rule_001")

	if len(dsl.GetRules()) != initialCount-1 {
		t.Errorf("Expected %d rules, got %d", initialCount-1, len(dsl.GetRules()))
	}
}

func TestRuleDSL_ExportRules(t *testing.T) {
	dsl := NewRuleDSL()

	tmpFile, err := os.CreateTemp("", "rules_test_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())
	tmpFile.Close()

	err = dsl.ExportRules(tmpFile.Name())
	if err != nil {
		t.Fatalf("ExportRules failed: %v", err)
	}

	// Verify file was created and has content
	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to read exported file: %v", err)
	}

	if len(data) == 0 {
		t.Error("Exported file is empty")
	}
}

func TestRuleDSL_NewRuleDSLFromFile(t *testing.T) {
	// Create a temporary rule file
	content := `[
		{
			"id": "test_rule",
			"name": "测试规则",
			"category": "正常",
			"priority": 1,
			"conditions": [{"field": "his_qty", "operator": ">", "value": 100}],
			"description": "测试"
		}
	]`

	tmpFile, err := os.CreateTemp("", "rules_test_*.json")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(content); err != nil {
		t.Fatalf("Failed to write temp file: %v", err)
	}
	tmpFile.Close()

	dsl, err := NewRuleDSLFromFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("NewRuleDSLFromFile failed: %v", err)
	}

	if len(dsl.GetRules()) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(dsl.GetRules()))
	}
}

func TestValidateRule(t *testing.T) {
	// Valid rule
	validRule := Rule{
		ID:          "test",
		Name:        "测试",
		Category:    CategoryNormal,
		Priority:    1,
		Conditions:  []RuleCondition{{Field: "his_qty", Operator: ">", Value: 100}},
		Description: "测试",
	}

	if err := ValidateRule(validRule); err != nil {
		t.Errorf("Valid rule should pass validation: %v", err)
	}

	// Invalid rule - empty ID
	invalidRule := Rule{
		ID:          "",
		Name:        "测试",
		Category:    CategoryNormal,
		Priority:    1,
		Conditions:  []RuleCondition{{Field: "his_qty", Operator: ">", Value: 100}},
		Description: "测试",
	}

	if err := ValidateRule(invalidRule); err == nil {
		t.Error("Rule with empty ID should fail validation")
	}

	// Invalid rule - no conditions
	invalidRule2 := Rule{
		ID:          "test2",
		Name:        "测试",
		Category:    CategoryNormal,
		Priority:    1,
		Conditions:  []RuleCondition{},
		Description: "测试",
	}

	if err := ValidateRule(invalidRule2); err == nil {
		t.Error("Rule with no conditions should fail validation")
	}

	// Invalid rule - invalid operator
	invalidRule3 := Rule{
		ID:          "test3",
		Name:        "测试",
		Category:    CategoryNormal,
		Priority:    1,
		Conditions:  []RuleCondition{{Field: "his_qty", Operator: "invalid", Value: 100}},
		Description: "测试",
	}

	if err := ValidateRule(invalidRule3); err == nil {
		t.Error("Rule with invalid operator should fail validation")
	}
}

func TestRuleFromJSON(t *testing.T) {
	jsonStr := `{"id":"json_rule","name":"JSON规则","category":"正常","priority":5,"conditions":[{"field":"his_qty","operator":">","value":50}],"description":"JSON测试"}`

	rule, err := RuleFromJSON(jsonStr)
	if err != nil {
		t.Fatalf("RuleFromJSON failed: %v", err)
	}

	if rule.ID != "json_rule" {
		t.Errorf("Expected ID 'json_rule', got '%s'", rule.ID)
	}

	if rule.Priority != 5 {
		t.Errorf("Expected priority 5, got %d", rule.Priority)
	}
}

func TestEvaluateCondition(t *testing.T) {
	dsl := NewRuleDSL()

	rec := ThreeWayRecord{
		HisQty:  120,
		HrpQty:  100,
		DeptQty: 90,
	}

	// Test his_hrp_diff > 2
	cond := RuleCondition{Field: "his_hrp_diff", Operator: ">", Value: 2}
	if !dsl.evaluateCondition(cond, rec) {
		t.Error("his_hrp_diff (20) > 2 should be true")
	}

	// Test his_qty > 100
	cond2 := RuleCondition{Field: "his_qty", Operator: ">", Value: 100}
	if !dsl.evaluateCondition(cond2, rec) {
		t.Error("his_qty (120) > 100 should be true")
	}

	// Test his_qty > 200 (false)
	cond3 := RuleCondition{Field: "his_qty", Operator: ">", Value: 200}
	if dsl.evaluateCondition(cond3, rec) {
		t.Error("his_qty (120) > 200 should be false")
	}
}