package reference

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/red-hat-data-services/rhai-install/cmd/rhai/internal/core"
	"helm.sh/helm/v4/pkg/action"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	u "k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/util/wait"
)

func condition(o *u.Unstructured, name string) bool {
	conditions, _, _ := u.NestedSlice(o.Object, "status", "conditions")
	for _, item := range conditions {
		c, _ := item.(map[string]any)
		if c["type"] == name && c["status"] == "True" && o.GetDeletionTimestamp() == nil {
			return c["observedGeneration"] == nil || c["observedGeneration"] == o.GetGeneration()
		}
	}
	return false
}

func ready(o *u.Unstructured) bool {
	switch o.GetKind() {
	case "CustomResourceDefinition":
		return condition(o, "Established")
	case "Gateway":
		return condition(o, "Programmed") && condition(o, "Accepted")
	case "Service":
		return field(o, "spec", "type") == "ClusterIP"
	case "InferenceService":
		return condition(o, "Ready") && field(o, "status", "url") == address
	case "MutatingWebhookConfiguration", "ValidatingWebhookConfiguration":
		hooks, _, _ := u.NestedSlice(o.Object, "webhooks")
		for _, item := range hooks {
			hook, _ := item.(map[string]any)
			ca, _, _ := u.NestedString(hook, "clientConfig", "caBundle")
			if ca == "" {
				return false
			}
		}
		return len(hooks) > 0
	default:
		return condition(o, "Ready")
	}
}

func (x *execution) await(ctx context.Context, o *u.Unstructured) error {
	timeout := 3 * time.Minute
	if o.GetKind() == "InferenceService" {
		timeout = 15 * time.Minute
	}
	return wait.PollUntilContextTimeout(ctx, 3*time.Second, timeout, true, func(ctx context.Context) (bool, error) {
		actual, err := x.resource(o).Get(ctx, o.GetName(), metav1.GetOptions{})
		if apierrors.IsNotFound(err) {
			return false, nil
		}
		if err != nil {
			return false, err
		}
		return ready(actual), nil
	})
}

type runHelm func(context.Context, string, action.DryRunStrategy) (string, error)

func (x *execution) apply(ctx context.Context, s stage, install runHelm) error {
	// Helm server dry run renders and checks ownership. Exercise admission
	// separately before registering the runtime with the new webhooks.
	if s.name == "serving-runtimes" {
		for _, o := range s.objects {
			if _, err := x.resource(o).Create(ctx, o, metav1.CreateOptions{DryRun: []string{metav1.DryRunAll}}); err != nil {
				return err
			}
		}
	}
	if s.helm {
		for _, mode := range []action.DryRunStrategy{action.DryRunServer, action.DryRunNone} {
			manifest, err := install(ctx, s.name, mode)
			if err != nil {
				return err
			}
			if mode == action.DryRunServer {
				rendered, err := decode([]byte(manifest))
				if err != nil || !reflect.DeepEqual(rendered, s.objects) {
					return fmt.Errorf("render changed")
				}
			}
		}
	} else {
		for _, dry := range [][]string{{metav1.DryRunAll}, nil} {
			for _, o := range s.objects {
				if _, err := x.resource(o).Create(ctx, o, metav1.CreateOptions{DryRun: dry}); err != nil {
					return err
				}
			}
		}
	}
	for _, o := range s.objects {
		switch o.GetKind() {
		case "Certificate", "Gateway", "InferenceService", "CustomResourceDefinition", "MutatingWebhookConfiguration", "ValidatingWebhookConfiguration":
			if err := x.await(ctx, o); err != nil {
				return err
			}
		}
	}
	if s.name == "inference-gateway" {
		return x.await(ctx, object("v1", "Service", namespace, gatewayService))
	}
	return nil
}

// Run always re-reads the inputs and cluster. Empty approval is review only.
func Run(ctx context.Context, r core.Inspection, dir, approval string, progress func(string)) (Plan, error) {
	x, err := prepare(ctx, r, dir)
	if err != nil {
		return Plan{}, err
	}
	if approval == "" {
		return x.plan, nil
	}
	if err = x.execute(ctx, approval, progress, x.helm); err != nil {
		return x.plan, err
	}
	return x.plan, nil
}

func (x *execution) execute(ctx context.Context, approval string, progress func(string), install runHelm) error {
	if approval == "" || approval != x.plan.Digest {
		return fmt.Errorf("approval mismatch, repeat the reference dry run")
	}
	for _, s := range x.stages {
		if ctx.Err() != nil {
			return fmt.Errorf("interrupted before %s", s.name)
		}
		progress(s.name)
		if s.name == "installation-record" {
			// The digest itself is derived after the receipt template is hashed.
			s.objects = []*u.Unstructured{s.objects[0].DeepCopy()}
			if err := u.SetNestedField(s.objects[0].Object, approval, "data", "approvalDigest"); err != nil {
				return err
			}
		}
		if err := x.apply(ctx, s, install); err != nil {
			// Helm and admission errors may contain rendered resources or server bodies.
			reason := "failed"
			if apierrors.IsForbidden(err) {
				reason = "access denied"
			}
			if apierrors.IsAlreadyExists(err) {
				reason = "resource already exists"
			}
			if ctx.Err() != nil {
				reason = "interrupted"
			}
			return fmt.Errorf("%s · %s", s.name, reason)
		}
	}
	return nil
}
