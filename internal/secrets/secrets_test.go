package secrets_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/alexfalkowski/infraops/v2/internal/secrets"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestOpaqueCredential(t *testing.T) {
	bearer, hash, err := secrets.GenerateOpaque("einblick", "abgleich")
	require.NoError(t, err)
	require.Regexp(t, `^einblick_abgleich_[A-Za-z0-9_-]{43}$`, bearer)
	digest := sha256.Sum256([]byte(bearer))
	require.Equal(t, hex.EncodeToString(digest[:]), hash)

	path := filepath.Join(t.TempDir(), "einblick-api")
	require.NoError(t, secrets.WriteFile(path, []byte(bearer)))
	require.ErrorIs(t, secrets.WriteFile(path, []byte("replacement")), os.ErrExist)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, bearer, string(data))
}

func TestBcryptPassword(t *testing.T) {
	password := strings.Repeat("ä", 35) + " \n"
	hash, err := secrets.Hash("bcrypt", strings.NewReader(password))
	require.NoError(t, err)
	require.NoError(t, bcrypt.CompareHashAndPassword(hash, []byte(password)))
	cost, err := bcrypt.Cost(hash)
	require.NoError(t, err)
	require.Equal(t, 10, cost)

	_, err = secrets.Hash("bcrypt", strings.NewReader(""))
	require.Error(t, err)
	_, err = secrets.Hash("bcrypt", strings.NewReader(password+"x"))
	require.Error(t, err)
}

func TestGeneratePairFollowsSymlinkBeforeParentDirectory(t *testing.T) {
	root := t.TempDir()
	keys := filepath.Join(root, "keys")
	version := filepath.Join(keys, "v1")
	current := filepath.Join(root, "current")
	require.NoError(t, os.MkdirAll(version, 0o700))
	require.NoError(t, os.Symlink(version, current))

	// Keep ".." in the input so the caller selects the parent of the symlink target.
	require.NoError(t, secrets.GeneratePair("ed25519", "", current+"/.."))

	for _, name := range []string{"ed25519_public", "ed25519_private"} {
		require.FileExists(t, filepath.Join(keys, name))
		require.NoFileExists(t, filepath.Join(root, name))
	}
}

func TestHTPasswdRegistry(t *testing.T) {
	first, err := secrets.Hash("bcrypt", strings.NewReader("first"))
	require.NoError(t, err)
	second, err := secrets.Hash("bcrypt", strings.NewReader("second"))
	require.NoError(t, err)

	users, err := secrets.UpdateRegistry("htpasswd", strings.NewReader(""), "alice", string(first), false)
	require.NoError(t, err)
	require.Equal(t, "alice:"+string(first)+"\n", string(users))
	users, err = secrets.UpdateRegistry("htpasswd", bytes.NewReader(users), "bob_2", string(first), false)
	require.NoError(t, err)
	_, err = secrets.UpdateRegistry("htpasswd", bytes.NewReader(users), "alice", string(second), false)
	require.Error(t, err)

	updated, err := secrets.UpdateRegistry("htpasswd", bytes.NewReader(users), "alice", string(second), true)
	require.NoError(t, err)
	require.Equal(t, "alice:"+string(second)+"\nbob_2:"+string(first)+"\n", string(updated))
	got, err := secrets.RegistryHash("htpasswd", bytes.NewReader(updated), "alice")
	require.NoError(t, err)
	require.Equal(t, second, got)

	for _, invalid := range []string{
		"alice:plaintext",
		"missing-colon",
		string(users) + string(users),
		"alice:" + strings.Replace(string(first), "$10$", "$09$", 1),
	} {
		_, err := secrets.RegistryHash("htpasswd", strings.NewReader(invalid), "alice")
		require.Error(t, err)
	}
	_, err = secrets.UpdateRegistry("htpasswd", bytes.NewReader(users), "bad\nname", string(first), false)
	require.Error(t, err)
}

func TestOpaqueRegistry(t *testing.T) {
	first := strings.Repeat("A", 64)
	second := strings.Repeat("b", 64)
	header := "id,subject,hash,expires_at\n"
	registry, err := secrets.UpdateRegistry("opaque-csv", strings.NewReader(""), "abgleich", first, false)
	require.NoError(t, err)
	require.Equal(t, header+"abgleich,service:abgleich,"+first+",\n", string(registry))
	got, err := secrets.RegistryHash("opaque-csv", bytes.NewReader(registry), "abgleich")
	require.NoError(t, err)
	require.Equal(t, strings.ToLower(first), string(got))

	expiry := "2030-01-01T00:00:00Z"
	current := string(registry) + "infraops,service:infraops," + first + "," + expiry + "\n"
	_, err = secrets.UpdateRegistry("opaque-csv", strings.NewReader(current), "infraops", second, false)
	require.Error(t, err)
	updated, err := secrets.UpdateRegistry("opaque-csv", strings.NewReader(current), "infraops", second, true)
	require.NoError(t, err)
	require.Equal(t, string(registry)+"infraops,service:infraops,"+second+","+expiry+"\n", string(updated))
}

func TestInvalidOpaqueRegistry(t *testing.T) {
	header := "id,subject,hash,expires_at\n"
	row := "abgleich,service:abgleich," + strings.Repeat("a", 64) + ",\n"
	for name, input := range map[string]string{
		"missing client": header,
		"missing header": row,
		"duplicate":      header + row + row,
		"wrong subject":  header + strings.Replace(row, "service:abgleich", "service:infraops", 1),
		"wrong columns":  header + row + "another,service:another,hash\n",
		"invalid digest": header + row + "another,service:another," + strings.Repeat("x", 64) + ",\n",
		"invalid expiry": header + strings.TrimSpace(row) + "2030-01-01",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := secrets.RegistryHash("opaque-csv", strings.NewReader(input), "abgleich")
			require.Error(t, err)
		})
	}
}
