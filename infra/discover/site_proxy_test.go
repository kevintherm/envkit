package discover

import "testing"

func TestFlyEnvProxyParsing(t *testing.T) {
	const managed = `#PWS-REVERSE-PROXY-BEGIN#
location ^~ /api {
  proxy_pass http://127.0.0.1:3000;
  proxy_set_header Host $http_host;
}
#PWS-REVERSE-PROXY-END#`
	rules, err := flyEnvProxyRules(managed + "\n" + managed)
	if err != nil || len(rules) != 1 || rules[0].Path != "/api" || rules[0].Upstream != "http://127.0.0.1:3000" {
		t.Fatalf("rules = %+v, err = %v", rules, err)
	}
	if _, err := flyEnvProxyRules("proxy_pass $target;"); err == nil {
		t.Fatal("accepted a custom proxy directive")
	}
}
