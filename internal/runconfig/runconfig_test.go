package runconfig

import "testing"

func TestParseSettingsCandidates(t *testing.T) {
	settings := `{"globalParams":[
		{"key":"appname","type":"multiple","optionType":"single","runningConfig":true,"encrypted":false,"metaData":"[\"a\",\"b\"]","defaultValue":"a","description":"应用"},
		{"key":"envname","type":"multiple","runningConfig":true,"metaData":"[\"staging\",\"prod\"]"},
		{"key":"CODEUP_TOKEN","encrypted":true,"runningConfig":false}
	]}`
	defs := ParseSettings(settings)
	if len(defs) != 3 {
		t.Fatalf("defs=%d", len(defs))
	}
	run := RunningParams(defs)
	if len(run) != 2 {
		t.Fatalf("running=%d", len(run))
	}
	if len(run[0].Options) != 2 || run[0].Options[1] != "b" || !run[0].RunningConfig {
		t.Fatalf("unexpected: %+v", run[0])
	}
	if len(run[1].Options) != 2 || run[1].Options[0] != "staging" {
		t.Fatalf("unexpected: %+v", run[1])
	}
	if defs[2].RunningConfig {
		t.Fatalf("token must not be running config")
	}
	if got := ParseSettings(""); len(got) != 0 {
		t.Fatalf("empty settings => %v", got)
	}
	if got := ParseSettings("not-json"); len(got) != 0 {
		t.Fatalf("bad json => %v", got)
	}
}

func TestRunInvocationJSON(t *testing.T) {
	s, err := RunInvocation{Envs: map[string]string{"envname": "prod"}, RunningBranchs: map[string]string{"https://repo.git": "master"}, Comment: "hi"}.JSON()
	if err != nil {
		t.Fatal(err)
	}
	if s != `{"envs":{"envname":"prod"},"runningBranchs":{"https://repo.git":"master"},"comment":"hi"}` {
		t.Fatalf("json=%s", s)
	}
}
