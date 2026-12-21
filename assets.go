package specorchestration

import "embed"

//go:embed .go-version skills checklists adapters templates/ci templates/hooks templates/pull-request templates/repo
//go:embed profiles scripts/verify.sh .editorconfig
//go:embed src/registry/check.go src/registry/inventory.go src/registry/policy.go src/registry/store.go
var Assets embed.FS
