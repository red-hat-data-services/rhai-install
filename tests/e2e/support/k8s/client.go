// Package k8s provides Kubernetes access for installation tests.
package k8s

import (
	"bytes"
	"fmt"

	"k8s.io/cli-runtime/pkg/genericclioptions"
	"k8s.io/cli-runtime/pkg/resource"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
)

type Client struct {
	*kubernetes.Clientset
	config *rest.Config
	flags  *genericclioptions.ConfigFlags
}

func NewClient(kubeconfig string, identity string) (*Client, error) {
	flags := genericclioptions.NewConfigFlags(false)
	flags.KubeConfig = &kubeconfig
	flags.Impersonate = &identity

	config, err := flags.ToRESTConfig()
	if err != nil {
		return nil, fmt.Errorf("load Kubernetes client configuration: %w", err)
	}

	api, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("create Kubernetes client: %w", err)
	}

	return &Client{Clientset: api, config: config, flags: flags}, nil
}

func (c *Client) Manifests(file string, data []byte) ([]*resource.Info, error) {
	infos, err := resource.NewBuilder(c.flags).Unstructured().Stream(bytes.NewReader(data), file).Do().Infos()
	if err != nil {
		return nil, fmt.Errorf("decode resources from %s: %w", file, err)
	}

	return infos, nil
}

func (c *Client) Resource(namespace string, ref string) (*resource.Info, error) {
	infos, err := resource.NewBuilder(c.flags).Unstructured().NamespaceParam(namespace).
		ResourceTypeOrNameArgs(true, ref).RequireObject(false).Do().Infos()
	if err != nil {
		return nil, fmt.Errorf("resolve %s in namespace %q: %w", ref, namespace, err)
	}
	if len(infos) != 1 {
		return nil, fmt.Errorf("expected one resource for %s, got %d", ref, len(infos))
	}

	return infos[0], nil
}
