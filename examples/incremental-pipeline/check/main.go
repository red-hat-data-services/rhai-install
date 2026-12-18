// Run from examples/incremental-pipeline with the planner binary as the only argument.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
)

type object = map[string]any

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func fixture(file string) object {
	data, err := os.ReadFile(file)
	must(err)
	var value object
	must(json.Unmarshal(data, &value))
	return value
}

func encode(value any) []byte {
	data, err := json.Marshal(value)
	must(err)
	return data
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: go run check/main.go ./plan")
		os.Exit(2)
	}
	failed := false
	check := func(name string, input, want object) {
		cmd := exec.Command(os.Args[1])
		cmd.Stdin = bytes.NewReader(encode(input))
		data, err := cmd.Output()
		if want == nil {
			if exit, rejected := err.(*exec.ExitError); rejected && exit.ExitCode() > 0 && len(data) == 0 {
				return
			}
			fmt.Printf("%s: expected nonzero exit and empty stdout\n", name)
			failed = true
			return
		}
		var got object
		if err != nil || json.Unmarshal(data, &got) != nil {
			fmt.Printf("%s: expected a JSON decision, got %q (exit error %v)\n", name, data, err)
			failed = true
			return
		}
		for _, k := range []string{"build", "test", "publish", "hold", "next"} {
			v, present := got[k]
			if !present || !bytes.Equal(encode(v), encode(want[k])) {
				fmt.Printf("%s: %s mismatch\n  want %s\n  got  %s\n", name, k, encode(want[k]), encode(v))
				failed = true
			}
		}
		if len(got) != len(want) {
			fmt.Printf("%s: unexpected decision keys\n", name)
			failed = true
		}
	}

	fresh := func() (object, object) { return fixture("input.json"), fixture("expected.json") }
	in, want := fresh()
	check("merged pin", in, want)

	// The qualification's other fields belong to the approved entry.
	for _, docs := range []any{in["baseline"], want["next"]} {
		p := docs.([]any)[0].(object)["spec"].(object)["products"].([]any)[0].(object)
		p["qualification"].(object)["keep"] = "existing"
	}
	check("preserve qualification fields", in, want)
	in, want = fresh()
	in["request"].(object)["trigger"] = "source-merge"
	delete(in["request"].(object), "digest")
	want["build"] = []string{"vllm-amd"}
	check("source build", in, want)

	in, want = fresh()
	in["bindings"].([]any)[1].(object)["peers"] = []string{"kserve"}
	want["hold"] = []string{}
	want["test"] = []string{"component/vllm-amd", "integration/openshift-ai/gpu-model-serving", "product/openshift-ai"}
	check("unrelated binding", in, want)
	in["channel"].(object)["committed"] = []string{"r2/openshift-ai"}
	empty := object{"build": []string{}, "test": []string{}, "publish": []string{}, "hold": []string{}, "next": nil}
	check("no remaining consumers", in, empty)
	in["request"].(object)["trigger"] = "source-merge"
	delete(in["request"].(object), "digest")
	check("no remaining source builds", in, empty)

	in, want = fresh()
	in["results"].(object)["component/vllm-amd"] = "reuse"
	in["results"].(object)["integration/openshift-ai/gpu-model-serving"] = "reuse"
	want["test"] = []string{"integration/rhai-inference/inference-serving", "product/openshift-ai"}
	check("reuse verified checks", in, want)
	in["results"].(object)["product/openshift-ai"] = "reuse"
	want["test"] = []string{"integration/rhai-inference/inference-serving"}
	check("reuse product check", in, want)

	in, want = fresh()
	in["baseline"] = want["next"]
	check("existing offer and Component", in, want)
	in["baseline"].([]any)[2].(object)["spec"].(object)["chart"] = object{"ref": "other"}
	check("conflicting Component", in, nil)

	in, _ = fresh()
	blocked := object{
		"build": []string{}, "test": []string{"component/vllm-amd"},
		"publish": []string{}, "hold": []string{"openshift-ai", "rhai-inference"}, "next": nil,
	}
	delete(in["results"].(object), "component/vllm-amd")
	check("missing component check", in, blocked)

	in, want = fresh()
	bindings := in["bindings"].([]any)
	sibling := fixture("input.json")["bindings"].([]any)[0].(object)
	sibling["feature"] = "batch"
	in["bindings"] = append(bindings, sibling)
	results := in["results"].(object)
	results["integration/openshift-ai/batch"] = "fail"
	checks := []string{
		"component/vllm-amd", "integration/openshift-ai/batch",
		"integration/openshift-ai/gpu-model-serving", "integration/rhai-inference/inference-serving",
	}
	blocked["test"] = checks
	check("one failed feature", in, blocked)
	results["integration/openshift-ai/batch"] = "pass"
	want["test"] = append(checks, "product/openshift-ai")
	product := want["next"].([]any)[0].(object)["spec"].(object)["products"].([]any)[0].(object)
	product["runtimes"] = append(product["runtimes"].([]any), object{
		"name": "vllm-amd", "version": "2.6.1", "feature": "batch", "platforms": sibling["platforms"],
	})
	check("two features in binding order", in, want)

	in, _ = fresh()
	in["channel"].(object)["committed"] = []string{"r2/openshift-ai"}
	blocked["test"] = []string{"component/vllm-amd", "integration/rhai-inference/inference-serving"}
	blocked["hold"] = []string{"rhai-inference"}
	check("partial replay", in, blocked)

	for _, field := range []string{"base", "digest"} {
		in, _ = fresh()
		delete(in["request"].(object), field)
		check("missing "+field, in, nil)
	}
	in, _ = fresh()
	delete(in["bindings"].([]any)[1].(object), "peers")
	check("missing peers", in, nil)

	in, _ = fresh()
	in["bindings"].([]any)[0].(object)["platforms"] = []string{"linux/arm64"}
	check("runtime outside product platforms", in, nil)

	if failed {
		os.Exit(1)
	}
	fmt.Println("All planner checks passed")
}
