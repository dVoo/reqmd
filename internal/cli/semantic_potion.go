package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/dVoo/reqmd/internal/search"

	potion "github.com/trengrj/go-potion"
)

// Semantic search sizing: the preset --semantic-model starts from, and the
// record count above which the vector index is refused (0 means unlimited).
const (
	defaultSemanticModel   = "blink-8m"
	defaultSemanticMaxReqs = 50000
)

// semanticPresets maps the names --semantic-model accepts onto the POTION models
// they load. A model's width is read from the loaded weights, never assumed.
var semanticPresets = map[string]potion.Model{
	"blink-8m":     potion.BLINK8M,
	"multilingual": potion.MULTILINGUAL128M,
	"base-4m":      potion.BASE4M,
}

// semanticPresetNames lists the presets in the order help and errors show them;
// the map above has no order of its own.
var semanticPresetNames = []string{"blink-8m", "multilingual", "base-4m"}

// Semantic statuses the serve handler reports while no engine exists. They spell
// the engine's own names, which internal/search keeps unexported.
const (
	statusSemanticOff      = "off"
	statusSemanticIndexing = "indexing"
	statusSemanticReady    = "ready"
	statusSemanticLimit    = "disabled_limit"
	statusSemanticError    = "error"
)

// semanticOptions is what the --semantic flags resolved to, plus the model cache
// directory resolved once at serve startup.
type semanticOptions struct {
	Enabled  bool
	Model    string
	MaxReqs  int
	CacheDir string
	// CacheErr is the cache-dir resolution failure. It is carried rather than
	// returned so it becomes a semantic status instead of a startup failure.
	CacheErr error
}

// embedderFactory loads the model the background index is built with. Tests
// inject a fake through it; production builds the go-potion adapter.
type embedderFactory func(ctx context.Context) (search.Embedder, error)

// resolveSemanticFlags validates the semantic flags and applies the two rules
// serve pins: an explicit --semantic-model implies --semantic, and
// REQMD_SEMANTIC_MODEL only selects the preset for a run that is already on.
func resolveSemanticFlags(enabled bool, model string, modelSet bool, maxReqs int, lookupEnv func(string) string) (semanticOptions, error) {
	if !modelSet {
		if preset := strings.TrimSpace(lookupEnv("REQMD_SEMANTIC_MODEL")); preset != "" {
			model = preset
		}
	}
	if maxReqs < 0 {
		return semanticOptions{}, fmt.Errorf("--semantic-max-reqs must not be negative (0 means unlimited), got %d", maxReqs)
	}
	enabled = enabled || modelSet
	// An unused preset is not validated: a stale REQMD_SEMANTIC_MODEL must not
	// stop a run that never turned semantic search on.
	if enabled {
		if _, ok := semanticPresets[model]; !ok {
			return semanticOptions{}, fmt.Errorf("unknown semantic model %q: valid presets are %s", model, strings.Join(semanticPresetNames, ", "))
		}
	}
	return semanticOptions{Enabled: enabled, Model: model, MaxReqs: maxReqs}, nil
}

// resolveModelCacheDir picks the directory the POTION weights are cached in:
// REQMD_MODEL_DIR, else an existing GO_POTION_HOME, else a reqmd directory under
// the user cache. Taking the environment as arguments keeps the precedence
// testable without mutating the process environment.
func resolveModelCacheDir(lookupEnv func(string) string, userCacheDir func() (string, error)) (string, error) {
	if dir := strings.TrimSpace(lookupEnv("REQMD_MODEL_DIR")); dir != "" {
		return dir, nil
	}
	if dir := strings.TrimSpace(lookupEnv("GO_POTION_HOME")); dir != "" {
		return dir, nil
	}
	base, err := userCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolving the model cache dir: %w", err)
	}
	return filepath.Join(base, "reqmd", "models"), nil
}

// modelCacheDir resolves the model cache dir from the process environment.
func modelCacheDir() (string, error) {
	return resolveModelCacheDir(os.Getenv, os.UserCacheDir)
}

// cacheLabel names the cache dir in the loading line, so a failed load points at
// where the weights were expected.
func (o semanticOptions) cacheLabel() string {
	if o.CacheDir != "" {
		return o.CacheDir
	}
	return "unresolved"
}

// potionEmbedder adapts a loaded *potion.Potion to search.Embedder. go-potion is
// immutable after load and safe for concurrent use, so no lock is needed.
type potionEmbedder struct {
	model *potion.Potion
}

// Dims is the width the loaded model produces.
func (e *potionEmbedder) Dims() int { return e.model.Dimensions() }

// Encode embeds one text.
func (e *potionEmbedder) Encode(text string) ([]float32, error) { return e.model.Encode(text) }

// EncodeMany embeds a batch, which is what indexing calls.
func (e *potionEmbedder) EncodeMany(texts []string) ([][]float32, error) {
	return e.model.EncodeMany(texts)
}

// Close releases the model's mapped weights.
func (e *potionEmbedder) Close() error { return e.model.Close() }

// potionHomeOnce makes the cache dir apply exactly once per process.
var potionHomeOnce sync.Once

// applyModelCacheDir points go-potion at the resolved cache dir before the first
// load. GO_POTION_HOME is the only cache knob the library offers.
func applyModelCacheDir(dir string) {
	potionHomeOnce.Do(func() {
		if dir != "" {
			_ = os.Setenv("GO_POTION_HOME", dir)
		}
	})
}

// loadPotionEmbedder is the production embedder factory: it applies the resolved
// cache dir and loads the preset's weights, downloading them on first use.
func loadPotionEmbedder(ctx context.Context, opts semanticOptions) (search.Embedder, error) {
	if opts.CacheErr != nil {
		return nil, opts.CacheErr
	}
	kind, ok := semanticPresets[opts.Model]
	if !ok {
		return nil, fmt.Errorf("unknown semantic model %q", opts.Model)
	}
	applyModelCacheDir(opts.CacheDir)
	model, err := potion.New(ctx, kind)
	if err != nil {
		return nil, fmt.Errorf("loading %q: %w", opts.Model, err)
	}
	return &potionEmbedder{model: model}, nil
}
