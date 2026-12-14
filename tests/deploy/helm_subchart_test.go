package deploy

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

var helmSubcharts = []string{
	"ontology", "repository", "registry",
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(wd, "../.."))
}

func helmTemplate(t *testing.T, args ...string) string {
	t.Helper()
	cmd := exec.Command("helm", append([]string{"template"}, args...)...)
	cmd.Dir = repoRoot(t)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("helm template %v: %v\n%s", args, err, out)
	}
	return string(out)
}

// TestHelmSubchartInstall verifies each service subchart renders (and optionally
// installs on kind). ADR-013 §2 / Wave 7.
func TestHelmSubchartInstall(t *testing.T) {
	root := repoRoot(t)
	valuesDir := filepath.Join(root, "deploy/helm/aes-platform/test-values/subcharts")

	for _, name := range helmSubcharts {
		name := name
		t.Run(name, func(t *testing.T) {
			chartPath := filepath.Join(root, "deploy/helm/aes-platform/charts", name)
			valuesPath := filepath.Join(valuesDir, name+".yaml")
			rendered := helmTemplate(t,
				"test-"+name, chartPath,
				"-f", valuesPath,
			)
			if !strings.Contains(rendered, "kind: Deployment") {
				t.Fatal("subchart template missing Deployment")
			}
			if !strings.Contains(rendered, "app.kubernetes.io/name: aes-"+name) {
				t.Fatalf("subchart template missing aes-%s label", name)
			}
			if !strings.Contains(rendered, "kind: Service") {
				t.Fatal("subchart template missing Service")
			}

			if os.Getenv("AES_KIND_TESTS") != "1" {
				t.Skip("set AES_KIND_TESTS=1 for kind subchart install")
			}

			ns := kindNamespace() + "-sc-" + name
			release := "sc-" + name
			installArgs := []string{
				"upgrade", "--install", release, chartPath,
				"-f", valuesPath,
				"-n", ns, "--create-namespace",
				"--wait", "--timeout", "5m",
			}
			install := exec.Command("helm", installArgs...)
			install.Dir = root
			out, err := install.CombinedOutput()
			if err != nil {
				t.Fatalf("helm install subchart %s: %v\n%s", name, err, out)
			}
			t.Cleanup(func() {
				_ = exec.Command("helm", "uninstall", release, "-n", ns).Run()
			})

			client := kindClient(t)
			ctx, cancel := contextWithTimeout(t)
			defer cancel()
			waitDeploymentsReady(t, ctx, client, ns, release)
		})
	}
}

// TestExternalSecretsSync verifies prod overlay renders ExternalSecret with pg-dsn.
func TestExternalSecretsSync(t *testing.T) {
	root := repoRoot(t)
	chartPath := filepath.Join(root, "deploy/helm/aes-platform")
	valuesProd := filepath.Join(chartPath, "values-prod.yaml")

	rendered := helmTemplate(t, "prod", chartPath, "-f", valuesProd)
	docs := splitYAMLDocuments(rendered)

	var found bool
	for _, doc := range docs {
		var meta struct {
			APIVersion string `yaml:"apiVersion"`
			Kind       string `yaml:"kind"`
			Metadata   struct {
				Name string `yaml:"name"`
			} `yaml:"metadata"`
			Spec struct {
				SecretStoreRef struct {
					Name string `yaml:"name"`
					Kind string `yaml:"kind"`
				} `yaml:"secretStoreRef"`
				Target struct {
					Name string `yaml:"name"`
				} `yaml:"target"`
				Data []struct {
					SecretKey string `yaml:"secretKey"`
				} `yaml:"data"`
			} `yaml:"spec"`
		}
		if err := yaml.Unmarshal([]byte(doc), &meta); err != nil {
			continue
		}
		if meta.Kind != "ExternalSecret" {
			continue
		}
		found = true
		if meta.Metadata.Name != "aes-prod-secrets" {
			t.Errorf("ExternalSecret name = %q, want aes-prod-secrets", meta.Metadata.Name)
		}
		if meta.Spec.SecretStoreRef.Kind != "ClusterSecretStore" {
			t.Errorf("secretStoreRef.kind = %q, want ClusterSecretStore", meta.Spec.SecretStoreRef.Kind)
		}

		keys := map[string]bool{}
		for _, d := range meta.Spec.Data {
			keys[d.SecretKey] = true
		}
		if !keys["pg-dsn"] {
			t.Errorf("ExternalSecret missing secretKey %q", "pg-dsn")
		}
	}
	if !found {
		t.Fatal("no ExternalSecret rendered with values-prod.yaml")
	}

	if os.Getenv("AES_KIND_TESTS") != "1" {
		t.Skip("set AES_KIND_TESTS=1 for kind ExternalSecret apply smoke")
	}

	// Apply rendered ExternalSecret when ESO CRD is present (mock store ref only).
	for _, doc := range docs {
		if !strings.Contains(doc, "kind: ExternalSecret") {
			continue
		}
		cmd := exec.Command("kubectl", "apply", "--dry-run=server", "-f", "-")
		cmd.Stdin = strings.NewReader(doc)
		out, err := cmd.CombinedOutput()
		if err != nil {
			if strings.Contains(string(out), "no matches for kind") {
				t.Skip("external-secrets CRD not installed on kind cluster")
			}
			t.Fatalf("kubectl apply --dry-run=server ExternalSecret: %v\n%s", err, out)
		}
		t.Log("ExternalSecret accepted by API server (dry-run)")
		return
	}
}

func splitYAMLDocuments(raw string) []string {
	parts := strings.Split(raw, "\n---")
	var docs []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		docs = append(docs, p)
	}
	return docs
}

func contextWithTimeout(t *testing.T) (context.Context, context.CancelFunc) {
	t.Helper()
	return context.WithTimeout(context.Background(), rolloutTimeout)
}
