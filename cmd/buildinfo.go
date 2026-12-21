package cmd

import "runtime/debug"

// useModuleVersion fills in Version when the binary was built without the release
// ldflags, as `go install …@v1.2.3` does, from the module version Go records
// in every binary. Call it before anything prints the version.
func useModuleVersion() {
	if Version != "dev" {
		return
	}
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "" || info.Main.Version == "(devel)" {
		return
	}
	Version = info.Main.Version
}
