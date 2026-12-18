package privatefile

import (
	"io"
	"os"
	"strings"
)

// These are the exact headers written by the credential stores. Avoid guessing
// from ordinary JSON fields in permissions, logs or account reports.
const (
	KeyFormat         = "Vulpine-Keys-v1"
	KeyHeader         = `{"Format":"` + KeyFormat + `",`
	SealedKeyHeader   = "Vulpine-Keys-DPAPI-v1\x00"
	storeHeader       = "{\"Format\":\"Vulpine-ChatGPT-Store-v1\","
	sealedStoreHeader = "Vulpine-ChatGPT-DPAPI-v1\x00"
)

/* ContainsStore recognizes raw account files in text, including command output. */
func ContainsStore(text string) bool {
	return strings.Contains(text, KeyHeader) || strings.Contains(text, SealedKeyHeader) || strings.Contains(text, storeHeader) || strings.Contains(text, sealedStoreHeader)
}

/* Output suppresses direct credential file dumps in command results. */
func Output(text string) string {
	if ContainsStore(text) {
		return ErrPrivate.Error()
	}
	return text
}

/* CheckContent reads the file signature without moving the backup source offset. */
func CheckContent(file *os.File) error {
	var header [max(len(storeHeader), len(sealedStoreHeader), len(KeyHeader), len(SealedKeyHeader))]byte
	n, err := file.ReadAt(header[:], 0)
	if err != nil && err != io.EOF {
		return err
	}
	if ContainsStore(string(header[:n])) {
		return ErrPrivate
	}
	return nil
}
