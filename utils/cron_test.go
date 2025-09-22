package utils

import (
	"testing"
)

func TestValidateCronScheduleAtLeastDaily(t *testing.T) {
	tests := []struct {
		name        string
		cronExpr    string
		expectedErr string
	}{
		// Valid cases
		{
			name:     "Valid daily",
			cronExpr: "0 0 12 * * *",
		},
		{
			name:     "Valid weekly",
			cronExpr: "0 30 3 * * 3",
		},
		{
			name:     "Valid monthly",
			cronExpr: "0 0 6 15 * *",
		},
		{
			name:     "Valid with leading zero",
			cronExpr: "05 05 05 * * *",
		},

		// Invalid cases - field count
		{
			name:        "Too few fields",
			cronExpr:    "0 30 3 * *",
			expectedErr: "cron must have exactly 6 fields (second minute hour day month weekday), got 5",
		},
		{
			name:        "Too many fields",
			cronExpr:    "0 0 12 * * * *",
			expectedErr: "cron must have exactly 6 fields (second minute hour day month weekday), got 7",
		},

		// Invalid cases - second field
		{
			name:        "Second field wildcard",
			cronExpr:    "* 0 12 * * *",
			expectedErr: "second field must be a single integer, got '*'",
		},
		{
			name:        "Second field range",
			cronExpr:    "0-5 0 12 * * *",
			expectedErr: "second field must be a single integer, got '0-5'",
		},
		{
			name:        "Second field list",
			cronExpr:    "0,30 0 12 * * *",
			expectedErr: "second field must be a single integer, got '0,30'",
		},
		{
			name:        "Second field step",
			cronExpr:    "*/10 0 12 * * *",
			expectedErr: "second field must be a single integer, got '*/10'",
		},

		// Multiple field errors
		{
			name:        "Multiple field errors",
			cronExpr:    "* * * * * *",
			expectedErr: "second field must be a single integer, got '*'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateCronScheduleAtLeastDaily(tt.cronExpr)

			if tt.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected validation to pass, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error '%s', but validation passed", tt.expectedErr)
				} else if err.Error() != tt.expectedErr {
					t.Errorf("Expected error '%s', got '%s'", tt.expectedErr, err.Error())
				}
			}
		})
	}
}

func TestValidateFixedField(t *testing.T) {
	tests := []struct {
		name        string
		field       string
		fieldName   string
		min         int
		max         int
		expectedErr string
	}{
		// Valid cases
		{
			name:      "Valid within range",
			field:     "15",
			fieldName: "test",
			min:       0,
			max:       30,
		},
		{
			name:      "Valid min boundary",
			field:     "0",
			fieldName: "test",
			min:       0,
			max:       100,
		},
		{
			name:      "Valid max boundary",
			field:     "100",
			fieldName: "test",
			min:       0,
			max:       100,
		},

		// Invalid cases
		{
			name:        "Wildcard",
			field:       "*",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '*'",
		},
		{
			name:        "Range expression",
			field:       "1-5",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '1-5'",
		},
		{
			name:        "List expression",
			field:       "1,2,3",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '1,2,3'",
		},
		{
			name:        "Step expression",
			field:       "*/5",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '*/5'",
		},
		{
			name:        "Below min",
			field:       "-5",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '-5'",
		},
		{
			name:        "Above max",
			field:       "150",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field: value 150 out of range [0-100]",
		},
		{
			name:        "Float number",
			field:       "12.5",
			fieldName:   "test",
			min:         0,
			max:         100,
			expectedErr: "test field must be a single integer, got '12.5'",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateFixedField(tt.field, tt.fieldName, tt.min, tt.max)

			if tt.expectedErr == "" {
				if err != nil {
					t.Errorf("Expected validation to pass, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("Expected error '%s', but validation passed", tt.expectedErr)
				} else if err.Error() != tt.expectedErr {
					t.Errorf("Expected error '%s', got '%s'", tt.expectedErr, err.Error())
				}
			}
		})
	}
}
