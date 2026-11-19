package domain

import "errors"

var (
	ErrNotFound     = errors.New("not found")
	ErrConflict     = errors.New("conflict")
	ErrReference    = errors.New("reference")
	ErrValidation   = errors.New("validation")
	ErrClient       = errors.New("client")
	ErrCredentials  = errors.New("credentials")
	ErrRefresh      = errors.New("refresh")
	ErrNoSigningKey = errors.New("signing key")
	ErrInUse        = errors.New("in use")
	ErrNoBid        = errors.New("no bid")
	ErrForbidden    = errors.New("forbidden")
)

// InUseError names the table that still references the row.
type InUseError struct {
	Ref string
}

// Error reports the blocking table.
func (e *InUseError) Error() string {
	if e.Ref == "" {
		return ErrInUse.Error()
	}
	return ErrInUse.Error() + ": " + e.Ref
}

// Unwrap marks the error as a row that is still in use.
func (e *InUseError) Unwrap() error {
	return ErrInUse
}

const (
	EntityProject                    = "project"
	EntityUser                       = "user"
	EntityCredential                 = "credential"
	EntityIdentity                   = "identity"
	EntityProjectUser                = "project_user"
	EntityOrganization               = "organization"
	EntityRole                       = "role"
	EntityRolePermission             = "role_permission"
	EntityMembership                 = "membership"
	EntityClient                     = "client"
	EntitySigningKey                 = "signing_key"
	EntitySession                    = "session"
	EntityTimeline                   = "timeline"
	EntityAuction                    = "auction"
	EntityCampaign                   = "campaign"
	EntityCampaignAuction            = "campaign_auction"
	EntityCampaignLimit              = "campaign_limit"
	EntityCreative                   = "creative"
	EntityVideoCreativeSettings      = "video_creative_settings"
	EntityURLCreativeSettings        = "url_creative_settings"
	EntityDisplayCreativeSettings    = "display_creative_settings"
	EntityNativeCreativeSettings     = "native_creative_settings"
	EntityNativeCreativeEventtracker = "native_creative_eventtracker"
	EntityNativeAssetType            = "native_asset_type"
	EntityNativeCreativeAsset        = "native_creative_asset"
	EntityCampaignTarget             = "campaign_target"
	EntityCampaignList               = "campaign_list"

	MetaOp     = "op"
	MetaInput  = "input"
	OpCreate   = "create"
	OpUpdate   = "update"
	OpDelete   = "delete"
	OpDisable  = "disable"
	OpReset    = "reset"
	OpRegister = "register"
	OpLogin    = "login"
	OpRefresh  = "refresh"
	OpLogout   = "logout"
)
