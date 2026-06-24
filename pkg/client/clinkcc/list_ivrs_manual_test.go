package clinkcc

import (
	"encoding/json"
	"testing"

	"eggtart-backend/pkg/config"
)

func initManualClinkClient(t *testing.T) {
	t.Helper()

	cfg, err := config.LoadConfig("../../../configs/config_local.yaml")
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	Init(cfg.ClinkCC.APIKey, cfg.ClinkCC.APISecret, cfg.ClinkCC.APIURL)
}

// TestManualListIVRs 手动测试天润 /cc/list_ivrs 接口。
//
// 在 IDE 里直接运行这个 test 即可；它会读取 configs/config_local.yaml 中的 clinkcc 配置，
// 并通过项目现有 clink client 的签名逻辑发起 GET 请求。
func TestManualListIVRs(t *testing.T) {
	initManualClinkClient(t)

	var resp map[string]any
	if err := GetClient().doGet("/cc/list_ivrs", nil, &resp); err != nil {
		t.Fatalf("list ivrs: %v", err)
	}

	b, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	t.Logf("response=%s", string(b))
}

type listIVRNodesManualRequest struct {
	IVRName string `json:"ivrName"`
}

// TestManualListIVRNodes 手动测试天润 /cc/list_ivr_nodes 接口。
//
// 需要测试其他 IVR 时，改下面的 ivrName 即可。
func TestManualListIVRNodes(t *testing.T) {
	initManualClinkClient(t)

	const ivrName = "一线升二线队列导航"

	var resp map[string]any
	if err := GetClient().doGet("/cc/list_ivr_nodes", &listIVRNodesManualRequest{
		IVRName: ivrName,
	}, &resp); err != nil {
		t.Fatalf("list ivr nodes: %v", err)
	}

	b, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		t.Fatalf("marshal response: %v", err)
	}
	t.Logf("response=%s", string(b))
}
