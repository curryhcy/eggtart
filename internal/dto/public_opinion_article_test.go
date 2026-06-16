package dto

import (
	"encoding/json"
	"testing"
)

func TestPublicOpinionArticleReceiveRequestUnmarshalAllowsEmptyValues(t *testing.T) {
	cases := []string{
		`{}`,
		`{"md5_doc_id":null,"headline":"","fans_cnt":null,"like_cnt":"","view_cnt":0}`,
		`{"fans_cnt":"12","data_source":"1"}`,
	}

	for _, tc := range cases {
		var req PublicOpinionArticleReceiveRequest
		if err := json.Unmarshal([]byte(tc), &req); err != nil {
			t.Fatalf("json.Unmarshal(%s) returned error: %v", tc, err)
		}
	}
}

func TestPublicOpinionArticleReceiveRequestUnmarshalRejectsInvalidInt(t *testing.T) {
	var req PublicOpinionArticleReceiveRequest
	if err := json.Unmarshal([]byte(`{"fans_cnt":"not-number"}`), &req); err == nil {
		t.Fatal("expected invalid int value to return error")
	}
}
