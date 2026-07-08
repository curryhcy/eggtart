package controller

import (
	"encoding/json"
	"strconv"
	"testing"

	"eggtart-backend/internal/dto"

	"github.com/stretchr/testify/require"
)

func TestRestrictedCustomerInfo(t *testing.T) {
	for _, userID := range []uint{1506, 1507, 1508} {
		t.Run(strconv.FormatUint(uint64(userID), 10), func(t *testing.T) {
			require.True(t, isRestrictedWorkbenchUser(userID))

			data, err := json.Marshal(restrictedCustomerInfo(&dto.CustomerInfo{
				InsuredName:       "杨王陈",
				CustomerName:      "杨王陈",
				CustomerPhone:     "13800000000",
				TotalPayAmount:    10,
				TotalRefundAmount: 0,
				CustomerAge:       31,
				PhoneLocation:     "江苏/南通",
				IDCardLocation:    "江苏省-南通市-启东市",
			}))
			require.NoError(t, err)
			require.JSONEq(t, `{
				"insuredName":"杨王陈",
				"customerName":"杨王陈",
				"totalPayAmount":10,
				"totalRefundAmount":0,
				"customerAge":31,
				"phoneLocation":"江苏/南通",
				"idCardLocation":"江苏省-南通市-启东市"
			}`, string(data))
		})
	}

	require.False(t, isRestrictedWorkbenchUser(1509))
}

func TestRestrictedInsurancePolicies(t *testing.T) {
	resp := restrictedInsurancePolicies(&dto.WorkbenchInsuranceIndexResponse{
		List: []map[string]any{
			{
				"status":                   1,
				"pre_proposal_paid_no":     "P001",
				"last_pay_sequence_time":   "2026-07-09 10:00:00",
				"created_at":               "2026-07-09 09:00:00",
				"last_pay_sequence_amount": 10,
				"total_amount":             100,
				"refund_amount":            0,
				"insurance_company":        "融盛保险经纪有限公司",
				"company_paid_cn":          "已支付",
				"customer_phone":           "13800000000",
			},
			{
				"status":            2,
				"insurance_company": "其他保险公司",
			},
		},
		Total:    2,
		Page:     1,
		PageSize: 50,
	})

	require.Equal(t, int64(1), resp.Total)
	require.Equal(t, 1, resp.Page)
	require.Equal(t, 50, resp.PageSize)
	require.Len(t, resp.List, 1)
	require.Equal(t, "融盛保险经纪有限公司", resp.List[0]["insurance_company"])
	require.NotContains(t, resp.List[0], "customer_phone")
	require.ElementsMatch(t, restrictedInsurancePolicyFields[:], mapKeys(resp.List[0]))
}

func mapKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}
