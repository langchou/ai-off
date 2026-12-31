package main

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func openRoot(where string) (registry.Key, string, error) {
	root, path, _ := strings.Cut(where, `\`)
	switch root {
	case "HKLM":
		return registry.LOCAL_MACHINE, path, nil
	case "HKCU":
		return registry.CURRENT_USER, path, nil
	}
	return 0, "", fmt.Errorf("unknown registry root %q", root)
}

func readRegistry(where, name string) (any, bool, error) {
	root, path, err := openRoot(where)
	if err != nil {
		return nil, false, err
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	defer k.Close()
	_, kind, err := k.GetValue(name, nil)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	switch kind {
	case registry.DWORD, registry.QWORD:
		n, _, err := k.GetIntegerValue(name)
		return float64(n), true, err
	case registry.SZ, registry.EXPAND_SZ:
		s, _, err := k.GetStringValue(name)
		return s, true, err
	}
	return nil, true, fmt.Errorf("%s\\%s has a type ai-off doesn't handle", where, name)
}

func writeRegistry(where, name string, value any) error {
	root, path, err := openRoot(where)
	if err != nil {
		return err
	}
	k, _, err := registry.CreateKey(root, path, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if s, ok := value.(string); ok {
		return k.SetStringValue(name, s)
	}
	n, ok := plain(value).(float64)
	if !ok {
		return fmt.Errorf("can't store %v in the registry", value)
	}
	return k.SetDWordValue(name, uint32(n))
}

func deleteRegistry(where, name string) error {
	root, path, err := openRoot(where)
	if err != nil {
		return err
	}
	k, err := registry.OpenKey(root, path, registry.SET_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	defer k.Close()
	if err := k.DeleteValue(name); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return err
	}
	return nil
}

// missingRegistryKeys lists the keys that writing to where would create.
func missingRegistryKeys(where string) (missing []string) {
	for strings.Contains(where, `\`) {
		root, path, err := openRoot(where)
		if err != nil {
			return nil
		}
		k, err := registry.OpenKey(root, path, registry.QUERY_VALUE)
		if err == nil {
			k.Close()
			return missing
		}
		missing = append(missing, where)
		where = where[:strings.LastIndexByte(where, '\\')]
	}
	return missing
}

func deleteEmptyRegistryKey(where string) error {
	root, path, err := openRoot(where)
	if err != nil {
		return err
	}
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|registry.ENUMERATE_SUB_KEYS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	info, err := k.Stat()
	k.Close()
	if err != nil || info.ValueCount > 0 || info.SubKeyCount > 0 {
		return err
	}
	return registry.DeleteKey(root, path)
}
