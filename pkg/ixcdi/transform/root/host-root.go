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

type hostRootTransformer transformer

var _ transform.Transformer = (*hostRootTransformer)(nil)

func (t hostRootTransformer) Transform(spec *specs.Spec) error {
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

func (t hostRootTransformer) applyToEdits(edits *specs.ContainerEdits) error {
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

func (t hostRootTransformer) transformDeviceNode(dn *specs.DeviceNode) *specs.DeviceNode {
	if dn.HostPath == "" {
		dn.HostPath = dn.Path
	}
	dn.HostPath = t.transformPath(dn.HostPath)
	return dn
}

func (t hostRootTransformer) transformHook(hook *specs.Hook) *specs.Hook {
	if hook.HookName != "startContainer" {
		hook.Path = t.transformPath(hook.Path)
	}
	if hook.HookName == "createContainer" || hook.HookName == "startContainer" {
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

func (t hostRootTransformer) transformMount(mount *specs.Mount) *specs.Mount {
	mount.HostPath = t.transformPath(mount.HostPath)
	return mount
}

func (t hostRootTransformer) transformPath(path string) string {
	return (transformer)(t).transformPath(path)
}
