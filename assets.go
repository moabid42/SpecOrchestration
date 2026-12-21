package specorchestration

import "embed"

//go:embed skills adapters templates profiles scripts/verify.sh .editorconfig src/registry/*.go
var Assets embed.FS
