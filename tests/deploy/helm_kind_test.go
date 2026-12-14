package deploy

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

const (
	helmReleaseLabel = "app.kubernetes.io/part-of=aes-platform"
	rolloutTimeout   = 10 * time.Minute
)

// TestHelmInstall verifies a helm-installed AES release is fully ready (AC-D2).
// CI runs `helm install` before this test; locally set AES_KIND_TESTS=1 with
// a kind cluster already provisioned.
func TestHelmInstall(t *testing.T) {
	kindTestsEnabled(t)
	client := kindClient(t)
	ns := kindNamespace()
	release := kindRelease()

	ctx, cancel := context.WithTimeout(context.Background(), rolloutTimeout)
	defer cancel()

	waitDeploymentsReady(t, ctx, client, ns, release)
	assertZeroFailedPods(t, client, ns)
	assertRepositoryReady(t, ctx, client, ns, release)
}

// TestRollingUpdate verifies a helm upgrade completes with zero failed pods
// (AC-D4, ADR-013 §4). CI performs `helm upgrade` with a bumped image tag
// before this test runs.
func TestRollingUpdate(t *testing.T) {
	kindTestsEnabled(t)
	client := kindClient(t)
	ns := kindNamespace()
	release := kindRelease()

	ctx, cancel := context.WithTimeout(context.Background(), rolloutTimeout)
	defer cancel()

	deployments, err := listReleaseDeployments(ctx, client, ns, release)
	if err != nil {
		t.Fatalf("list deployments: %v", err)
	}
	if len(deployments) == 0 {
		t.Fatal("no AES deployments found for release")
	}

	deadline := time.Now().Add(rolloutTimeout)
	for time.Now().Before(deadline) {
		allReady := true
		for i := range deployments {
			current, err := client.AppsV1().Deployments(ns).Get(ctx, deployments[i].Name, metav1.GetOptions{})
			if err != nil {
				t.Fatalf("get deployment %s: %v", deployments[i].Name, err)
			}
			if current.Status.UpdatedReplicas < *current.Spec.Replicas ||
				current.Status.ReadyReplicas < *current.Spec.Replicas ||
				current.Status.AvailableReplicas < *current.Spec.Replicas {
				allReady = false
				break
			}
			for _, cond := range current.Status.Conditions {
				if cond.Type == appsv1.DeploymentProgressing &&
					cond.Status == corev1.ConditionFalse {
					t.Fatalf("deployment %s rollout failed: %s", current.Name, cond.Message)
				}
			}
		}
		assertZeroFailedPods(t, client, ns)
		if allReady {
			t.Logf("all %d deployments ready after rolling update", len(deployments))
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("rollout not complete within %s", rolloutTimeout)
		case <-time.After(3 * time.Second):
		}
	}
	t.Fatalf("rollout not complete within %s", rolloutTimeout)
}

func kindTestsEnabled(t *testing.T) {
	t.Helper()
	if os.Getenv("AES_KIND_TESTS") != "1" {
		t.Skip("set AES_KIND_TESTS=1 to run kind deploy tests")
	}
}

func kindClient(t *testing.T) *kubernetes.Clientset {
	t.Helper()
	// Prefer in-cluster / kubeconfig via kubectl-compatible env.
	cfgPath := os.Getenv("KUBECONFIG")
	if cfgPath == "" {
		home, _ := os.UserHomeDir()
		cfgPath = home + "/.kube/config"
	}
	cfg, err := clientcmd.BuildConfigFromFlags("", cfgPath)
	if err != nil {
		t.Fatalf("kubeconfig: %v", err)
	}
	client, err := kubernetes.NewForConfig(cfg)
	if err != nil {
		t.Fatalf("kubernetes client: %v", err)
	}
	return client
}

func kindNamespace() string {
	if ns := os.Getenv("AES_KIND_NAMESPACE"); ns != "" {
		return ns
	}
	return "default"
}

func kindRelease() string {
	if r := os.Getenv("AES_KIND_HELM_RELEASE"); r != "" {
		return r
	}
	return "aes"
}

func listReleaseDeployments(ctx context.Context, client kubernetes.Interface, ns, release string) ([]appsv1.Deployment, error) {
	list, err := client.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{
		LabelSelector: helmReleaseLabel,
	})
	if err != nil {
		return nil, err
	}
	prefix := release + "-"
	var out []appsv1.Deployment
	for _, d := range list.Items {
		if len(d.Name) >= len(prefix) && d.Name[:len(prefix)] == prefix {
			out = append(out, d)
		}
	}
	return out, nil
}

func waitDeploymentsReady(t *testing.T, ctx context.Context, client kubernetes.Interface, ns, release string) {
	t.Helper()
	deadline := time.Now().Add(rolloutTimeout)
	for time.Now().Before(deadline) {
		deployments, err := listReleaseDeployments(ctx, client, ns, release)
		if err != nil {
			t.Fatalf("list deployments: %v", err)
		}
		if len(deployments) == 0 {
			select {
			case <-ctx.Done():
				t.Fatal("no deployments found for release")
			case <-time.After(5 * time.Second):
				continue
			}
		}
		allReady := true
		for _, dep := range deployments {
			if dep.Spec.Replicas == nil || dep.Status.ReadyReplicas < *dep.Spec.Replicas {
				allReady = false
				t.Logf("waiting for %s (%d/%d ready)", dep.Name, dep.Status.ReadyReplicas, ptrVal(dep.Spec.Replicas))
				break
			}
		}
		if allReady {
			t.Logf("%d deployments ready", len(deployments))
			return
		}
		select {
		case <-ctx.Done():
			t.Fatalf("deployments not ready within %s", rolloutTimeout)
		case <-time.After(5 * time.Second):
		}
	}
}

func assertZeroFailedPods(t *testing.T, client kubernetes.Interface, ns string) {
	t.Helper()
	pods, err := client.CoreV1().Pods(ns).List(context.Background(), metav1.ListOptions{
		LabelSelector: helmReleaseLabel,
	})
	if err != nil {
		t.Fatalf("list pods: %v", err)
	}
	for _, pod := range pods.Items {
		if pod.Status.Phase == corev1.PodFailed {
			t.Errorf("pod %s in Failed phase", pod.Name)
		}
		for _, cs := range pod.Status.ContainerStatuses {
			if cs.State.Terminated != nil && cs.State.Terminated.ExitCode != 0 {
				t.Errorf("container %s in pod %s terminated with exit %d",
					cs.Name, pod.Name, cs.State.Terminated.ExitCode)
			}
		}
	}
}

func assertRepositoryReady(t *testing.T, ctx context.Context, client kubernetes.Interface, ns, release string) {
	t.Helper()
	_ = client
	if addr := os.Getenv("AES_KIND_REPOSITORY_ADDR"); addr != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addr+"/readyz", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("repository /readyz: %v", err)
		}
		defer func() { _ = resp.Body.Close() }()
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			t.Fatalf("repository /readyz status=%d body=%s", resp.StatusCode, body)
		}
		return
	}

	svcName := release + "-repository"
	pfCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	cmd := exec.CommandContext(pfCtx, "kubectl", "-n", ns, "port-forward", "svc/"+svcName, "18082:8080")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("port-forward: %v", err)
	}
	defer func() { _ = cmd.Process.Kill() }()

	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://127.0.0.1:18082/readyz", nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err == nil {
			_ = resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(time.Second)
	}
	t.Fatalf("repository not ready via port-forward")
}

func ptrVal(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
