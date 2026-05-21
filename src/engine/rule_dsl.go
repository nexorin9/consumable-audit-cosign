package engine

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// RuleCondition defines a single condition in a rule
type RuleCondition struct {
	Field    string  // Field name: "his_qty", "hrp_qty", "dept_qty", "his_hrp_diff", etc.
	Operator string  // Operator: ">", "<", ">=", "<=", "==", "!=", "abs_gt"
	Value    float64 // Threshold value
}

// Rule represents a classification rule
type Rule struct {
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Category    DiffCategory   `json:"category"`
	Priority    int            `json:"priority"`    // Lower number = higher priority
	Conditions  []RuleCondition `json:"conditions"`  // All conditions must be true (AND)
	Description string         `json:"description"` // Human-readable description
}

// RuleDSL manages classification rules
type RuleDSL struct {
	rules []Rule
}

// NewRuleDSL creates a new RuleDSL with default rules
func NewRuleDSL() *RuleDSL {
	return &RuleDSL{
		rules: getDefaultRules(),
	}
}

// NewRuleDSLFromFile loads rules from a JSON file
func NewRuleDSLFromFile(path string) (*RuleDSL, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read rule file: %w", err)
	}

	var rules []Rule
	if err := json.Unmarshal(data, &rules); err != nil {
		return nil, fmt.Errorf("failed to parse rule file: %w", err)
	}

	return &RuleDSL{rules: rules}, nil
}

// Evaluate evaluates a three-way record against all rules
func (dsl *RuleDSL) Evaluate(record ThreeWayRecord) CategoryResult {
	for _, rule := range dsl.rules {
		if dsl.evaluateRule(rule, record) {
			return CategoryResult{
				Category:   rule.Category,
				Confidence: 1.0,
				Reason:    rule.Description,
			}
		}
	}

	// No rule matched - fall back to using the categorizer
	categorizer := NewCategorizer()
	return categorizer.Categorize(record)
}

// evaluateRule checks if a single rule matches the record
func (dsl *RuleDSL) evaluateRule(rule Rule, record ThreeWayRecord) bool {
	for _, cond := range rule.Conditions {
		if !dsl.evaluateCondition(cond, record) {
			return false
		}
	}
	return true
}

// evaluateCondition evaluates a single condition against a record
func (dsl *RuleDSL) evaluateCondition(cond RuleCondition, record ThreeWayRecord) bool {
	var fieldValue float64

	switch cond.Field {
	case "his_qty":
		fieldValue = record.HisQty
	case "hrp_qty":
		fieldValue = record.HrpQty
	case "dept_qty":
		fieldValue = record.DeptQty
	case "his_hrp_diff":
		fieldValue = record.HisQty - record.HrpQty
	case "his_dept_diff":
		fieldValue = record.HisQty - record.DeptQty
	case "hrp_dept_diff":
		fieldValue = record.HrpQty - record.DeptQty
	default:
		return false
	}

	switch cond.Operator {
	case ">":
		return fieldValue > cond.Value
	case "<":
		return fieldValue < cond.Value
	case ">=":
		return fieldValue >= cond.Value
	case "<=":
		return fieldValue <= cond.Value
	case "==":
		return fieldValue == cond.Value
	case "!=":
		return fieldValue != cond.Value
	case "abs_gt":
		if fieldValue < 0 {
			fieldValue = -fieldValue
		}
		return fieldValue > cond.Value
	default:
		return false
	}
}

// getDefaultRules returns the default rule set
func getDefaultRules() []Rule {
	return []Rule{
		{
			ID:          "rule_001",
			Name:        "退库未处理",
			Category:    CategoryReturnNotProcessed,
			Priority:    1,
			Conditions:  []RuleCondition{{Field: "his_hrp_diff", Operator: "<", Value: -2}},
			Description: "HIS计费量小于HRP出库量，存在退库未处理",
		},
		{
			ID:          "rule_002",
			Name:        "领用未消耗",
			Category:    CategoryConsumedNotUsed,
			Priority:    2,
			Conditions:  []RuleCondition{
				{Field: "his_hrp_diff", Operator: ">", Value: 2},
				{Field: "his_dept_diff", Operator: ">", Value: 5},
			},
			Description: "HIS计费量大于HRP出库量，且HIS大于二级库实耗，领用未消耗",
		},
		{
			ID:          "rule_003",
			Name:        "计费未出库",
			Category:    CategoryBillingNotOut,
			Priority:    3,
			Conditions:  []RuleCondition{
				{Field: "his_hrp_diff", Operator: ">", Value: 2},
				{Field: "his_dept_diff", Operator: "<=", Value: 5},
			},
			Description: "HIS计费量大于HRP出库量，但与二级库接近，计费未出库",
		},
		{
			ID:          "rule_004",
			Name:        "盘点差异",
			Category:    CategoryStocktakeDiff,
			Priority:    4,
			Conditions:  []RuleCondition{{Field: "his_dept_diff", Operator: "abs_gt", Value: 5}},
			Description: "HIS与二级库差异超过阈值，存在盘点差异",
		},
	}
}

// ExportRules exports rules to JSON file
func (dsl *RuleDSL) ExportRules(path string) error {
	data, err := json.MarshalIndent(dsl.rules, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal rules: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write rule file: %w", err)
	}

	return nil
}

// AddRule adds a new rule to the DSL
func (dsl *RuleDSL) AddRule(rule Rule) {
	dsl.rules = append(dsl.rules, rule)
}

// RemoveRule removes a rule by ID
func (dsl *RuleDSL) RemoveRule(id string) {
	for i, rule := range dsl.rules {
		if rule.ID == id {
			dsl.rules = append(dsl.rules[:i], dsl.rules[i+1:]...)
			return
		}
	}
}

// GetRules returns all rules
func (dsl *RuleDSL) GetRules() []Rule {
	return dsl.rules
}

// ValidateRule checks if a rule definition is valid
func ValidateRule(rule Rule) error {
	if rule.ID == "" {
		return fmt.Errorf("rule ID cannot be empty")
	}

	if rule.Category == "" {
		return fmt.Errorf("rule category cannot be empty")
	}

	if len(rule.Conditions) == 0 {
		return fmt.Errorf("rule must have at least one condition")
	}

	validOperators := []string{">", "<", ">=", "<=", "==", "!=", "abs_gt"}
	validFields := []string{"his_qty", "hrp_qty", "dept_qty", "his_hrp_diff", "his_dept_diff", "hrp_dept_diff"}

	for _, cond := range rule.Conditions {
		if !contains(validOperators, cond.Operator) {
			return fmt.Errorf("invalid operator: %s", cond.Operator)
		}
		if !contains(validFields, cond.Field) {
			return fmt.Errorf("invalid field: %s", cond.Field)
		}
	}

	return nil
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// RuleFromJSON parses a rule from JSON string
func RuleFromJSON(jsonStr string) (*Rule, error) {
	var rule Rule
	if err := json.Unmarshal([]byte(jsonStr), &rule); err != nil {
		return nil, fmt.Errorf("failed to parse rule JSON: %w", err)
	}
	return &rule, nil
}

// ParseRuleScript parses a rule script in simple text format
// Format: "ID|Name|Category|Priority|Field|Operator|Value;Field|Operator|Value|Description"
func ParseRuleScript(script string) (*Rule, error) {
	parts := strings.Split(script, "|")
	if len(parts) < 8 {
		return nil, fmt.Errorf("invalid rule script format")
	}

	priority := 0
	fmt.Sscanf(parts[3], "%d", &priority)

	conditions := []RuleCondition{}
	condParts := strings.Split(parts[5], ";")
	for _, cp := range condParts {
		condTokens := strings.Split(cp, ",")
		if len(condTokens) != 3 {
			continue
		}

		var value float64
		fmt.Sscanf(condTokens[2], "%f", &value)

		conditions = append(conditions, RuleCondition{
			Field:    condTokens[0],
			Operator: condTokens[1],
			Value:    value,
		})
	}

	return &Rule{
		ID:          parts[0],
		Name:        parts[1],
		Category:    DiffCategory(parts[2]),
		Priority:    priority,
		Conditions:  conditions,
		Description: parts[7],
	}, nil
}