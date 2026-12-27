//go:build tests_group_all

package archive_extractor

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/anchore/ar"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// arMemberHeader builds a 60-byte ar member header with the given raw size field.
func arMemberHeader(name, size string) string {
	return fmt.Sprintf("%-16s%-12s%-6s%-6s%-8s%-10s`\n", name, "0", "0", "0", "100644", size)
}

func writeDebFixture(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fixture.deb")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestDebArchiverNegativeMemberSize(t *testing.T) {
	path := writeDebFixture(t, "!<arch>\n"+arMemberHeader("debian-binary", "-1")+"2.0\n")
	err := DebArchiver{}.ExtractArchive(path, processingReadingFunc, params())
	assert.ErrorIs(t, err, ar.ErrHeader)
}

func TestDebArchiverNotAnArArchive(t *testing.T) {
	path := writeDebFixture(t, "this is not an ar archive at all")
	err := DebArchiver{}.ExtractArchive(path, processingReadingFunc, params())
	assert.ErrorIs(t, err, ar.ErrBadMagicHeader)
}

func TestDebArchiverTruncatedMember(t *testing.T) {
	path := writeDebFixture(t, "!<arch>\n"+arMemberHeader("data.tar.gz", "100")+"only10byte")
	err := DebArchiver{}.ExtractArchive(path, processingReadingFunc, params())
	assert.ErrorIs(t, err, io.ErrUnexpectedEOF)
}

func TestDebArchiver(t *testing.T) {
	za := &DebArchiver{}
	funcParams := params()
	if err := za.ExtractArchive("./fixtures/test.deb", processingFunc, funcParams); err != nil {
		fmt.Print(err.Error())
		t.Fatal(err)
	}
	ad := funcParams["archiveData"].(*ArchiveData)
	assert.Equal(t, ad.Name, "data.tar.xz")
	assert.Equal(t, ad.ModTime, int64(1485714631))
	assert.Equal(t, ad.IsFolder, false)
	assert.Equal(t, ad.Size, int64(42284))
}

func TestDebArchiverLimitNumberOfEntries(t *testing.T) {
	za := &DebArchiver{
		MaxNumberOfEntries: 1,
	}
	err := za.ExtractArchive("./fixtures/test.deb", processingReadingFunc, params())
	assert.EqualError(t, err, ErrTooManyEntries.Error())
}

func TestDebArchiverLimitNumberOfEntriesNotReached(t *testing.T) {
	za := &DebArchiver{
		MaxNumberOfEntries: 10,
	}
	err := za.ExtractArchive("./fixtures/test.deb", processingReadingFunc, params())
	assert.NoError(t, err)
}

func TestDebArchiverMaxRatioNotReached(t *testing.T) {
	za := &DebArchiver{
		MaxCompressRatio: 1,
	}
	err := za.ExtractArchive("./fixtures/test.deb", processingReadingFunc, params())
	assert.NoError(t, err)
}

func TestDebArchiverSkipFoldersCheck(t *testing.T) {
	za := &DebArchiver{
		MaxCompressRatio:   1,
		MaxNumberOfEntries: 3,
	}
	paramsMap := params()

	var entries []string
	processor := func(header *ArchiveHeader, params map[string]interface{}) error {
		entries = append(entries, header.Name)
		return nil
	}

	archivePath := "./fixtures/testslashesinentrynames.deb"

	// Default behaviour, skip entries that look like folders
	err := za.ExtractArchive(archivePath, processor, paramsMap)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(entries))

	// Explicitly skip entries that look like folders
	paramsMap[DebArchiverSkipFoldersCheckParamsKey] = false
	err = za.ExtractArchive(archivePath, processor, paramsMap)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(entries))

	// Don't skip entries that look like folders
	paramsMap[DebArchiverSkipFoldersCheckParamsKey] = true
	err = za.ExtractArchive(archivePath, processor, paramsMap)
	assert.NoError(t, err)
	assert.Equal(t, 3, len(entries))
}
