//go:build !windows

package main

import "errors"

var errNoRegistry = errors.New("this computer has no registry")

func readRegistry(string, string) (any, bool, error) { return nil, false, errNoRegistry }
func writeRegistry(string, string, any) error        { return errNoRegistry }
func deleteRegistry(string, string) error            { return errNoRegistry }
func missingRegistryKeys(string) []string            { return nil }
func deleteEmptyRegistryKey(string) error            { return errNoRegistry }
