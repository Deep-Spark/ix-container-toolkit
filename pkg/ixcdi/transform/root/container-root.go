/**
# Copyright (c) 2026, Shanghai Iluvatar CoreX Semiconductor Co., Ltd.
**/

package root

import (
	"fmt"
	"strings"

	"tags.cncf.io/container-device-interface/specs-go"

	"gitee.com/deep-spark/ix-container-runtime/pkg/ixcdi/transform"
)

type containerRootTransformer transformer

var _ transform.Transformer = (*containerRootTransformer)(nil)

func (t containerRootTransformer) Transform(spec *specs.Spec) error {
	if spec == nil {
		return nil
	}
	for i := range spec.Devices {
		if err := t.applyToEdits(&spec.Devices[i].ContainerEdits); err != nil {
			return fmt.Errorf("failed to apply root transform to device %s: %w", spec.Devices[i].Name, err)
		}
	}
	if err := t.applyToEdits(&spec.ContainerEdits); err != nil {
		return fmt.Errorf("failed to apply root transform to spec: %w", err)
	}
	return nil
}

func (t containerRootTransformer) applyToEdits(edits *specs.ContainerEdits) error {
	for i, dn := range edits.DeviceNodes {
		edits.DeviceNodes[i] = t.transformDeviceNode(dn)
	}
	for i, hook := range edits.Hooks {
		edits.Hooks[i] = t.transformHook(hook)
	}
	for i, mount := range edits.Mounts {
		edits.Mounts[i] = t.transformMount(mount)
	}
	return nil
}

func (t containerRootTransformer) transformDeviceNode(dn *specs.DeviceNode) *specs.DeviceNode {
	dn.Path = t.transformPath(dn.Path)
	return dn
}

func (t containerRootTransformer) transformHook(hook *specs.Hook) *specs.Hook {
	if hook.HookName == "startContainer" {
		hook.Path = t.transformPath(hook.Path)
	}
	if hook.HookName != "createContainer" && hook.HookName != "startContainer" {
		return hook
	}
	var args []string
	for _, arg := range hook.Args {
		if !strings.Contains(arg, "::") {
			args = append(args, t.transformPath(arg))
			continue
		}
		split := strings.SplitN(arg, "::", 2)
		split[0] = t.transformPath(split[0])
		split[1] = t.transformPath(split[1])
		args = append(args, strings.Join(split, "::"))
	}
	hook.Args = args
	return hook
}

func (t containerRootTransformer) transformMount(mount *specs.Mount) *specs.Mount {
	mount.ContainerPath = t.transformPath(mount.ContainerPath)
	return mount
}

func (t containerRootTransformer) transformPath(path string) string {
	return (transformer)(t).transformPath(path)
}
