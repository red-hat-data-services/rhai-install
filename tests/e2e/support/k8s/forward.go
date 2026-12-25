package k8s

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/tools/portforward"
)

// ForwardService resolves a numeric service port on a single backing pod.
func (c *Client) ForwardService(ctx context.Context, namespace string, name string, port int) (string, error) {
	core := c.CoreV1()
	svc, err := core.Services(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		return "", fmt.Errorf("get service %s/%s: %w", namespace, name, err)
	}
	if len(svc.Spec.Selector) == 0 {
		return "", fmt.Errorf("service %s/%s has no pod selector", namespace, name)
	}

	pods, err := core.Pods(namespace).List(ctx, metav1.ListOptions{
		LabelSelector: labels.SelectorFromSet(svc.Spec.Selector).String(),
	})
	if err != nil {
		return "", fmt.Errorf("list pods for service %s/%s: %w", namespace, name, err)
	}
	if len(pods.Items) != 1 {
		return "", fmt.Errorf("service %s/%s selects %d pods, expected one", namespace, name, len(pods.Items))
	}

	for _, p := range svc.Spec.Ports {
		if int(p.Port) == port && p.TargetPort.IntVal > 0 {
			return c.ForwardPod(ctx, namespace, pods.Items[0].Name, int(p.TargetPort.IntVal))
		}
	}
	return "", fmt.Errorf("service %s/%s has no numeric target for port %d", namespace, name, port)
}

// ForwardPod binds an ephemeral loopback port until ctx is canceled.
func (c *Client) ForwardPod(ctx context.Context, namespace string, pod string, port int) (string, error) {
	endpoint := c.CoreV1().RESTClient().Post().Namespace(namespace).Resource("pods").
		Name(pod).SubResource("portforward").URL()

	dialer, err := portforward.NewSPDYOverWebsocketDialerForStreaming(endpoint, c.config)
	if err != nil {
		return "", fmt.Errorf("create port-forward dialer for %s/%s: %w", namespace, pod, err)
	}

	ready := make(chan struct{})
	forwarder, err := portforward.NewOnAddressesForStreamingWithContext(ctx, dialer,
		[]string{"127.0.0.1"}, []string{fmt.Sprintf(":%d", port)}, ready, io.Discard, os.Stderr)
	if err != nil {
		return "", fmt.Errorf("prepare port forward for %s/%s: %w", namespace, pod, err)
	}

	done := make(chan error, 1)
	go func() { done <- forwarder.ForwardPorts() }()

	select {
	case err := <-done:
		if err == nil {
			err = fmt.Errorf("port forward stopped before listening")
		}
		return "", fmt.Errorf("forward port %d on %s/%s: %w", port, namespace, pod, err)
	case <-ctx.Done():
		return "", fmt.Errorf("forward port %d on %s/%s: %w", port, namespace, pod, ctx.Err())
	case <-time.After(30 * time.Second):
		return "", fmt.Errorf("timed out forwarding port %d on %s/%s", port, namespace, pod)
	case <-ready:
	}

	ports, err := forwarder.GetPorts()
	if err != nil {
		return "", fmt.Errorf("resolve local port for %s/%s: %w", namespace, pod, err)
	}

	return fmt.Sprintf("127.0.0.1:%d", ports[0].Local), nil
}
