// Package updater implements self-update: fetch a JSON manifest, compare versions,
// download the build for this platform with a SHA-256 check and replace the running
// executable (or hand the user an installer when the folder is not writable).
//
// Nothing here ever executes a file that failed its checksum: Download verifies the hash
// of a temporary file and only then gives it its final name.
package updater
