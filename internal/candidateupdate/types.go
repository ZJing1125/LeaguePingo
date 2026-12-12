// Package candidateupdate downloads pinned internal Electron artifacts only.
// It is not wired to a product updater and never installs or executes a file.
package candidateupdate

import "errors"

const (
	ArtifactName           = "leaguepingo-candidate-setup.exe"
	MapName                = ArtifactName + ".blockmap"
	MaxArtifactBytes int64 = 512 << 20
	MaxMapBytes      int64 = 4 << 20
	MaxMapJSON       int64 = 8 << 20
	maxRequests            = 128
)

var (
	ErrManifest         = errors.New("invalid internal candidate manifest")
	ErrDirection        = errors.New("candidate source direction refused")
	ErrSource           = errors.New("update source refused")
	ErrNetwork          = errors.New("update transport unavailable")
	ErrRateLimited      = errors.New("update source rate limited")
	ErrResponse         = errors.New("invalid update response")
	ErrIntegrity        = errors.New("update integrity failed")
	ErrBudget           = errors.New("update budget exceeded")
	ErrRangeUnsupported = errors.New("update ranges unsupported")
	ErrStage            = errors.New("update staging unavailable")
)

type Artifact struct {
	Name   string `json:"name"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
	SHA512 string `json:"sha512"`
}
type Manifest struct {
	SchemaVersion          int      `json:"schemaVersion"`
	Kind                   string   `json:"kind"`
	Channel                string   `json:"channel"`
	Platform               string   `json:"platform"`
	Commit                 string   `json:"commit"`
	Version                string   `json:"version"`
	SourceReceiptSHA256    string   `json:"sourceReceiptSha256"`
	InstallerReceiptSHA256 string   `json:"installerReceiptSha256"`
	SupportsUpgrade        bool     `json:"supportsUpgrade"`
	AutomaticUpdate        bool     `json:"automaticUpdate"`
	Signed                 bool     `json:"signed"`
	DefaultDelivery        bool     `json:"defaultDelivery"`
	RealClientAcceptance   string   `json:"realClientAcceptance"`
	Artifact               Artifact `json:"artifact"`
	Blockmap               Artifact `json:"blockmap"`
}
type Base struct {
	Manifest              Manifest
	ArtifactPath, MapPath string
}
type Plan struct {
	Target        Manifest
	Base          *Base
	SourceCommits []string
}
type Result struct {
	Commit           string `json:"commit"`
	Mode             string `json:"mode"`
	ReusedBytes      int64  `json:"reusedBytes"`
	TransferredBytes int64  `json:"transferredBytes"`
	Requests         int    `json:"requests"`
	File             string `json:"-"`
}
