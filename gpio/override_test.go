package gpio

import (
	"testing"
)

func TestOverride(t *testing.T) {
	var nonExistentOverride Override = 0
	nonExistentOverride -= 1

	overrideTests := []struct {
		name           string
		override       Override
		input          bool
		expectedOutput bool
	}{
		{name: "none_true", override: OverrideNone, input: true, expectedOutput: true},
		{name: "none_false", override: OverrideNone, input: false, expectedOutput: false},
		{name: "invert_true", override: OverrideInvert, input: true, expectedOutput: false},
		{name: "invert_false", override: OverrideInvert, input: false, expectedOutput: true},
		{name: "always0_true", override: OverrideAlways0, input: true, expectedOutput: false},
		{name: "always0_false", override: OverrideAlways0, input: false, expectedOutput: false},
		{name: "always1_true", override: OverrideAlways1, input: true, expectedOutput: true},
		{name: "always1_false", override: OverrideAlways1, input: false, expectedOutput: true},
		{name: "error_true", override: nonExistentOverride, input: true, expectedOutput: true},
		{name: "error_false", override: nonExistentOverride, input: false, expectedOutput: false},
	}

	for _, testCase := range overrideTests {
		t.Run(testCase.name, func(t *testing.T) {
			actualOutput := testCase.override.ApplyTo(testCase.input)
			if testCase.expectedOutput != actualOutput {
				t.Errorf("expected output to be %v, got %v", testCase.expectedOutput, actualOutput)
			}
		})
	}
}
