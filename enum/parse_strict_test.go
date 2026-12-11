package enum_test

import (
	"testing"

	"github.com/effective-security/x/enum"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseStrict(t *testing.T) {
	t.Parallel()
	tcases := []struct {
		val    string
		exp    Severity_Enum
		parsed Severity_Enum // the result of Parse
		err    string
	}{
		{val: "Low", exp: Severity_Low, parsed: Severity_Low},
		{val: "Invalid", exp: Severity_Invalid, parsed: Severity_Invalid},
		{val: "Low|High", exp: Severity_Low | Severity_High, parsed: Severity_Low | Severity_High},
		{val: "Low,High", exp: Severity_Low | Severity_High, parsed: Severity_Low | Severity_High},
		// Parse does not trim
		{val: " Low , High ", exp: Severity_Low | Severity_High},
		{val: "Low\t|\nHigh", exp: Severity_Low | Severity_High},

		{val: "", err: `""`},
		{val: " ", err: `""`},
		{val: "low", err: `"low"`},
		{val: "Low,", err: `""`, parsed: Severity_Low},
		{val: "Low,Hihg", err: `"Hihg"`, parsed: Severity_Low},
		// only one separator is used
		{val: "Low|High,Medium", err: `"High,Medium"`, parsed: Severity_Low},
		{val: "4", err: `"4"`},
	}
	for _, tc := range tcases {
		t.Run(tc.val, func(t *testing.T) {
			assert.Equal(t, tc.parsed, enum.Parse[Severity_Enum](tc.val))

			res, err := enum.ParseStrict[Severity_Enum](tc.val)
			assert.Equal(t, tc.exp, res)
			if tc.err == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), "unknown value "+tc.err+", supported: ")
			assert.Contains(t, err.Error(), "Critical")
		})
	}
}
