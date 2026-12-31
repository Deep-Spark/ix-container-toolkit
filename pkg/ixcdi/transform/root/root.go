/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package root

import (
	"path/filepath"
	"strings"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform/noop"
)

type transformer struct {
	root       string
	targetRoot string
}

type builder struct {
	transformer
	relativeTo string
}

func (b *builder) build() transform.Transformer {
	if b.root == b.targetRoot {
		return noop.New()
	}
	if b.relativeTo == "container" {
		return containerRootTransformer(b.transformer)
	}
	return hostRootTransformer(b.transformer)
}

func New(opts ...Option) transform.Transformer {
	b := &builder{}
	for _, opt := range opts {
		opt(b)
	}
	return b.build()
}

func (t transformer) transformPath(path string) string {
	if !strings.HasPrefix(path, t.root) {
		return path
	}
	return filepath.Join(t.targetRoot, strings.TrimPrefix(path, t.root))
}

type Option func(*builder)

func WithRoot(root string) Option {
	return func(b *builder) {
		b.root = root
	}
}

func WithTargetRoot(root string) Option {
	return func(b *builder) {
		b.targetRoot = root
	}
}

func WithRelativeTo(relativeTo string) Option {
	return func(b *builder) {
		b.relativeTo = relativeTo
	}
}
