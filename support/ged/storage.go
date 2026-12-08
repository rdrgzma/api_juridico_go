package ged

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"app/models"
)

const MaxUploadBytes = 20 << 20 // 20 MB

var extensoesPermitidas = map[string]bool{
	".pdf":  true,
	".doc":  true,
	".docx": true,
	".xls":  true,
	".xlsx": true,
	".csv":  true,
	".txt":  true,
	".rtf":  true,
	".odt":  true,
	".ods":  true,
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
	".zip":  true,
	".p7s":  true,
	".xml":  true,
}

var safeInlineMimes = map[string]bool{
	"application/pdf": true,
	"image/png":       true,
	"image/jpeg":      true,
	"image/webp":      true,
}

type SavedFileInfo struct {
	UUID           string
	NomeOriginal   string
	CaminhoStorage string
	MimeType       string
	Extensao       string
	TamanhoBytes   int64
	Sha256         string
}

func SaveMultipartFile(file multipart.File, header *multipart.FileHeader, scopeDir string) (SavedFileInfo, error) {
	if header.Size > MaxUploadBytes {
		return SavedFileInfo{}, fmt.Errorf("arquivo excede o limite de 20 MB")
	}

	origName := filepath.Base(strings.TrimSpace(header.Filename))
	if origName == "" || origName == "." {
		origName = "documento"
	}
	ext := strings.ToLower(filepath.Ext(origName))
	if !extensoesPermitidas[ext] {
		return SavedFileInfo{}, fmt.Errorf("extensão '%s' não permitida por política de segurança", ext)
	}

	docUUID := uuid.NewString()
	relPath := filepath.Join("storage", "ged", scopeDir, docUUID+".bin")
	if err := os.MkdirAll(filepath.Dir(relPath), 0o750); err != nil {
		return SavedFileInfo{}, err
	}

	dst, err := os.OpenFile(relPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return SavedFileInfo{}, err
	}

	hasher := sha256.New()
	limited := io.LimitReader(file, MaxUploadBytes+1)
	written, copyErr := io.Copy(io.MultiWriter(dst, hasher), limited)
	closeErr := dst.Close()
	if copyErr != nil {
		_ = os.Remove(relPath)
		return SavedFileInfo{}, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(relPath)
		return SavedFileInfo{}, closeErr
	}
	if written > MaxUploadBytes {
		_ = os.Remove(relPath)
		return SavedFileInfo{}, fmt.Errorf("arquivo excede o limite de 20 MB")
	}

	mimeType := strings.TrimSpace(header.Header.Get("Content-Type"))
	if mimeType == "" || mimeType == "application/octet-stream" {
		if byExt := mime.TypeByExtension(ext); byExt != "" {
			mimeType = byExt
		} else {
			mimeType = "application/octet-stream"
		}
	}
	// Sanitiza MIME perigoso caso enviado no header
	if strings.Contains(strings.ToLower(mimeType), "html") || strings.Contains(strings.ToLower(mimeType), "svg") || strings.Contains(strings.ToLower(mimeType), "javascript") {
		mimeType = "application/octet-stream"
	}

	return SavedFileInfo{
		UUID:           docUUID,
		NomeOriginal:   origName,
		CaminhoStorage: filepath.ToSlash(relPath),
		MimeType:       mimeType,
		Extensao:       ext,
		TamanhoBytes:   written,
		Sha256:         hex.EncodeToString(hasher.Sum(nil)),
	}, nil
}

func SaveBytes(data []byte, origName, contentType, scopeDir string) (SavedFileInfo, error) {
	if int64(len(data)) == 0 {
		return SavedFileInfo{}, fmt.Errorf("arquivo baixado está vazio")
	}
	if int64(len(data)) > MaxUploadBytes {
		return SavedFileInfo{}, fmt.Errorf("arquivo excede o limite de 20 MB")
	}

	origName = filepath.Base(strings.TrimSpace(origName))
	if origName == "" || origName == "." || origName == "/" {
		origName = "documento"
	}
	ext := strings.ToLower(filepath.Ext(origName))
	ctLower := strings.ToLower(strings.TrimSpace(contentType))
	if ext == "" {
		switch {
		case strings.Contains(ctLower, "pdf") || strings.HasPrefix(string(data), "%PDF-"):
			ext = ".pdf"
			origName += ".pdf"
		case strings.Contains(ctLower, "png"):
			ext = ".png"
			origName += ".png"
		case strings.Contains(ctLower, "jpeg") || strings.Contains(ctLower, "jpg"):
			ext = ".jpg"
			origName += ".jpg"
		case strings.Contains(ctLower, "text/plain"):
			ext = ".txt"
			origName += ".txt"
		default:
			ext = ".pdf"
			origName += ".pdf"
		}
	}
	if !extensoesPermitidas[ext] {
		return SavedFileInfo{}, fmt.Errorf("extensão '%s' não permitida por política de segurança", ext)
	}

	docUUID := uuid.NewString()
	relPath := filepath.Join("storage", "ged", scopeDir, docUUID+".bin")
	if err := os.MkdirAll(filepath.Dir(relPath), 0o750); err != nil {
		return SavedFileInfo{}, err
	}
	if err := os.WriteFile(relPath, data, 0o640); err != nil {
		return SavedFileInfo{}, err
	}

	sum := sha256.Sum256(data)
	mimeType := strings.TrimSpace(strings.Split(contentType, ";")[0])
	if mimeType == "" || mimeType == "application/octet-stream" {
		if strings.HasPrefix(string(data), "%PDF-") {
			mimeType = "application/pdf"
		} else if byExt := mime.TypeByExtension(ext); byExt != "" {
			mimeType = byExt
		} else {
			mimeType = "application/octet-stream"
		}
	}
	if strings.Contains(strings.ToLower(mimeType), "html") || strings.Contains(strings.ToLower(mimeType), "svg") || strings.Contains(strings.ToLower(mimeType), "javascript") {
		mimeType = "application/octet-stream"
	}

	return SavedFileInfo{
		UUID:           docUUID,
		NomeOriginal:   origName,
		CaminhoStorage: filepath.ToSlash(relPath),
		MimeType:       mimeType,
		Extensao:       ext,
		TamanhoBytes:   int64(len(data)),
		Sha256:         hex.EncodeToString(sum[:]),
	}, nil
}

func DeleteStoredFile(relPath string) {
	clean := filepath.Clean(relPath)
	if strings.HasPrefix(clean, filepath.Join("storage", "ged")) {
		_ = os.Remove(clean)
	}
}

func SanitizeFilename(name string) string {
	name = filepath.Base(name)
	name = strings.ReplaceAll(name, `"`, "")
	name = strings.ReplaceAll(name, "\r", "")
	name = strings.ReplaceAll(name, "\n", "")
	if name == "" {
		return "documento"
	}
	return name
}

func SafeDisposition(mimeType, filename string, inlineRequested bool) string {
	safe := SanitizeFilename(filename)
	baseMime := strings.ToLower(strings.TrimSpace(strings.Split(mimeType, ";")[0]))
	if inlineRequested && safeInlineMimes[baseMime] {
		return fmt.Sprintf(`inline; filename="%s"`, safe)
	}
	return fmt.Sprintf(`attachment; filename="%s"`, safe)
}

func PortalCanRead(doc models.GedDocumento, user *models.User, cliID int64) bool {
	if user == nil || doc.EscopoTenant != "portal" || doc.ClienteID == nil || *doc.ClienteID != cliID {
		return false
	}
	if doc.Visibilidade == "privado" {
		return doc.OwnerUserID == user.ID
	}
	return true
}

func PortalCanModify(doc models.GedDocumento, user *models.User, cliID int64) bool {
	if !PortalCanRead(doc, user, cliID) {
		return false
	}
	if doc.Visibilidade == "privado" {
		return doc.OwnerUserID == user.ID
	}
	return doc.OwnerUserID == user.ID || user.IsAdmin() || user.IsCliente()
}

func AdminCanRead(doc models.GedDocumento, user *models.User) bool {
	if user == nil || !user.IsAdmin() || doc.EscopoTenant != "admin_saas" {
		return false
	}
	if doc.Visibilidade == "privado" {
		return doc.OwnerUserID == user.ID
	}
	return true
}

func AdminCanModify(doc models.GedDocumento, user *models.User) bool {
	return AdminCanRead(doc, user)
}

func ReadStoredBytes(doc models.GedDocumento) ([]byte, error) {
	clean := filepath.Clean(doc.CaminhoStorage)
	if !strings.HasPrefix(clean, filepath.Join("storage", "ged")) {
		return nil, fmt.Errorf("caminho de storage inválido")
	}
	return os.ReadFile(clean)
}

func DetectMimeForResponse(doc models.GedDocumento, data []byte) string {
	m := strings.TrimSpace(strings.Split(doc.MimeType, ";")[0])
	if m == "" || m == "application/octet-stream" {
		detected := http.DetectContentType(data)
		if !strings.Contains(detected, "html") && !strings.Contains(detected, "script") {
			m = detected
		} else {
			m = "application/octet-stream"
		}
	}
	return m
}
