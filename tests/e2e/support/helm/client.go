// Package helm installs packaged charts on the test cluster.
package helm

import (
	"context"
	"fmt"
	"time"

	"helm.sh/helm/v4/pkg/action"
	chart "helm.sh/helm/v4/pkg/chart/v2"
	"helm.sh/helm/v4/pkg/kube"
	"k8s.io/cli-runtime/pkg/genericclioptions"
)

type Client struct {
	kubeconfig string
}

func NewClient(kubeconfig string) *Client {
	return &Client{kubeconfig: kubeconfig}
}

type Release struct {
	Name      string
	Namespace string
	Chart     *chart.Chart `json:"-"`
	Values    map[string]any
	SkipWait  bool
}

func (c *Client) configuration(namespace string) (*action.Configuration, error) {
	flags := genericclioptions.NewConfigFlags(false)
	flags.Namespace = &namespace
	flags.KubeConfig = &c.kubeconfig

	cfg := action.NewConfiguration()
	if err := cfg.Init(flags, namespace, "secret"); err != nil {
		return nil, fmt.Errorf("initialize Helm in namespace %s: %w", namespace, err)
	}

	return cfg, nil
}

// DryRun renders a packaged release without contacting a cluster.
func DryRun(ctx context.Context, release Release) error {
	install := action.NewInstall(action.NewConfiguration())
	install.DryRunStrategy = action.DryRunClient
	install.ReleaseName = release.Name
	install.Namespace = release.Namespace
	install.IncludeCRDs = true

	if _, err := install.RunWithContext(ctx, release.Chart, release.Values); err != nil {
		return fmt.Errorf("render %s/%s: %w", release.Namespace, release.Name, err)
	}

	return nil
}

func (c *Client) Install(ctx context.Context, release Release) error {
	if release.Chart == nil {
		return fmt.Errorf("missing chart for release %s", release.Name)
	}

	cfg, err := c.configuration(release.Namespace)
	if err != nil {
		return fmt.Errorf("prepare installation of %s: %w", release.Name, err)
	}

	install := action.NewInstall(cfg)
	install.ReleaseName = release.Name
	install.Namespace = release.Namespace
	install.Timeout = 3 * time.Minute
	install.WaitStrategy = kube.StatusWatcherStrategy
	if release.SkipWait {
		install.WaitStrategy = kube.HookOnlyStrategy
	}

	if _, err := install.RunWithContext(ctx, release.Chart, release.Values); err != nil {
		return fmt.Errorf("install %s/%s: %w", release.Namespace, release.Name, err)
	}

	return nil
}

func (c *Client) Uninstall(release Release) error {
	cfg, err := c.configuration(release.Namespace)
	if err != nil {
		return fmt.Errorf("prepare removal of %s: %w", release.Name, err)
	}

	uninstall := action.NewUninstall(cfg)
	uninstall.WaitStrategy = kube.StatusWatcherStrategy
	uninstall.Timeout = 3 * time.Minute
	uninstall.DeletionPropagation = "foreground"

	if _, err := uninstall.Run(release.Name); err != nil {
		return fmt.Errorf("uninstall %s/%s: %w", release.Namespace, release.Name, err)
	}

	return nil
}
