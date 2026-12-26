package secrets_test

import (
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
