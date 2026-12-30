package tagging

import "testing"

func TestNameTags(t *testing.T) {
	yes := []string{"order-api-prod", "pay-gateway-prod-v2", "order-production", "x_prd_sync", "online-api", "订单生产环境", "svc-线上"}
	for _, n := range yes {
		if got := NameTags(n); len(got) != 1 || got[0].Tag != "prod" {
			t.Errorf("NameTags(%q)=%v, want prod", n, got)
		}
	}
	no := []string{"order-api-staging", "product-service", "preprod-api", "order-api", "production2"}
	for _, n := range no {
		if got := NameTags(n); len(got) != 0 {
			t.Errorf("NameTags(%q)=%v, want none", n, got)
		}
	}
}

func TestRuntimeVarTags(t *testing.T) {
	cases := []struct {
		params map[string]string
		want   bool
	}{
		{map[string]string{"envname": "prod"}, true},
		{map[string]string{"ENV": "production"}, true},
		{map[string]string{"env_name": "prd-hz"}, true},
		{map[string]string{"environment": "staging"}, false},
		{map[string]string{"envname": "dev"}, false},
		{map[string]string{"prod": "true"}, true},
		{map[string]string{"prod": "false"}, false},
		{map[string]string{"cluster": "prod-hz"}, false},
		{map[string]string{"tenant": "prod"}, false},
		{map[string]string{"envType": "线上"}, true},
		{map[string]string{"envname": "PREPROD"}, false},
	}
	for _, c := range cases {
		got := RuntimeVarTags(c.params)
		if (len(got) > 0) != c.want {
			t.Errorf("RuntimeVarTags(%v)=%v, want %v", c.params, got, c.want)
		}
	}
	got := RuntimeVarTags(map[string]string{"envname": "prod"})
	if len(got) != 1 || got[0].Reason != "参数 envname=prod" {
		t.Fatalf("unexpected reason: %+v", got)
	}
}
