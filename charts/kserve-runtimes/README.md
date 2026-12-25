# vLLM CPU runtime for Linux amd64

This chart creates the cluster-wide `csr-kserve-vllm-cpu-x86` runtime.
It requires the KServe ClusterServingRuntime API. The ARM64 Kind example
uses an LLMInferenceServiceConfig instead.

Set [image](values.yaml) to a full image reference to use a mirror.
Keep the same digest and architecture. KServe expands the model name
when it creates the predictor.
