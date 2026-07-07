package dao

import "testing"

func TestBuildLLMRiskAlertDeliveries(t *testing.T) {
	deliveries := buildLLMRiskAlertDeliveries("LLMRISK42", []uint64{101, 205})
	if len(deliveries) != 2 {
		t.Fatalf("delivery count = %d, want 2", len(deliveries))
	}
	if deliveries[0].DeliveryID != "LLMRISK42_1" || deliveries[0].UserID != 101 {
		t.Fatalf("first delivery = %+v", deliveries[0])
	}
	if deliveries[1].DeliveryID != "LLMRISK42_2" || deliveries[1].UserID != 205 {
		t.Fatalf("second delivery = %+v", deliveries[1])
	}

	if got := buildLLMRiskAlertDeliveries("LLMRISK43", nil); len(got) != 0 {
		t.Fatalf("empty manager list produced %d deliveries", len(got))
	}
}
