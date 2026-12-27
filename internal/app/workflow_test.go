package app

import "testing"

func TestSSHWorkflowDefaults(t *testing.T) {
	for _, name := range []string{"ci.yml", "ci.yaml"} {
		files := map[string]bool{".github/workflows/" + name: true}
		p := Project{Dir: t.TempDir()}
		p.Port = 1111
		p.detectWorkflow(files)
		if p.Workflow != name {
			t.Fatal("HTTPS workflow detection changed")
		}
		p.Workflow = ""
		save(p.file("deploy_key"), "test")
		p.detectWorkflow(files)
		if p.Workflow != "" || p.Port != 1111 || !p.ci("test") {
			t.Fatal("SSH should preserve the custom port and skip automatic Actions checks")
		}
		p.Workflow = "required.yml"
		p.detectWorkflow(files)
		if p.Workflow != "required.yml" {
			t.Fatal("explicit check lost")
		}
		p.Workflow = ""
		save(p.file("token"), "test")
		p.detectWorkflow(files)
		if p.Workflow != name {
			t.Fatal("missing workflow with API credentials")
		}
	}
}
