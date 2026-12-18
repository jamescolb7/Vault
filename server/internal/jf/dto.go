package jf

import (
	"strings"
	"time"

	"vault-server/internal/models"
)

// Field sets and defaults follow the Jellyfin OpenAPI spec. Non-nullable
// fields must always be present: jellyfin-sdk-kotlin (used by Wholphin)
// fails to deserialize objects that are missing them.

// APIVersion is the Jellyfin version whose API these routes follow.
const APIVersion = "12.4.0"

const ProductName = "Jellyfin Server"

// guid formats a UUID the way Jellyfin serializes Guids: 32 hex, no dashes.
func guid(id string) string { return strings.ReplaceAll(id, "-", "") }

type PublicSystemInfo struct {
	LocalAddress           string `json:"LocalAddress"`
	ServerName             string `json:"ServerName"`
	Version                string `json:"Version"`
	ProductName            string `json:"ProductName"`
	OperatingSystem        string `json:"OperatingSystem"`
	ID                     string `json:"Id"`
	StartupWizardCompleted bool   `json:"StartupWizardCompleted"`
}

type SystemInfo struct {
	PublicSystemInfo
	HasPendingRestart        bool  `json:"HasPendingRestart"`
	IsShuttingDown           bool  `json:"IsShuttingDown"`
	SupportsLibraryMonitor   bool  `json:"SupportsLibraryMonitor"`
	WebSocketPortNumber      int   `json:"WebSocketPortNumber"`
	CompletedInstallations   []any `json:"CompletedInstallations"`
	CanSelfRestart           bool  `json:"CanSelfRestart"`
	CanLaunchWebBrowser      bool  `json:"CanLaunchWebBrowser"`
	CastReceiverApplications []any `json:"CastReceiverApplications"`
	HasUpdateAvailable       bool  `json:"HasUpdateAvailable"`
}

type BrandingOptions struct {
	LoginDisclaimer     string `json:"LoginDisclaimer"`
	CustomCSS           string `json:"CustomCss"`
	SplashscreenEnabled bool   `json:"SplashscreenEnabled"`
}

type UserConfiguration struct {
	AudioLanguagePreference    string   `json:"AudioLanguagePreference"`
	PlayDefaultAudioTrack      bool     `json:"PlayDefaultAudioTrack"`
	SubtitleLanguagePreference string   `json:"SubtitleLanguagePreference"`
	DisplayMissingEpisodes     bool     `json:"DisplayMissingEpisodes"`
	GroupedFolders             []string `json:"GroupedFolders"`
	SubtitleMode               string   `json:"SubtitleMode"`
	DisplayCollectionsView     bool     `json:"DisplayCollectionsView"`
	EnableLocalPassword        bool     `json:"EnableLocalPassword"`
	OrderedViews               []string `json:"OrderedViews"`
	LatestItemsExcludes        []string `json:"LatestItemsExcludes"`
	MyMediaExcludes            []string `json:"MyMediaExcludes"`
	HidePlayedInLatest         bool     `json:"HidePlayedInLatest"`
	RememberAudioSelections    bool     `json:"RememberAudioSelections"`
	RememberSubtitleSelections bool     `json:"RememberSubtitleSelections"`
	EnableNextEpisodeAutoPlay  bool     `json:"EnableNextEpisodeAutoPlay"`
}

type UserPolicy struct {
	IsAdministrator                  bool     `json:"IsAdministrator"`
	IsHidden                         bool     `json:"IsHidden"`
	EnableCollectionManagement       bool     `json:"EnableCollectionManagement"`
	EnableSubtitleManagement         bool     `json:"EnableSubtitleManagement"`
	EnableLyricManagement            bool     `json:"EnableLyricManagement"`
	IsDisabled                       bool     `json:"IsDisabled"`
	BlockedTags                      []string `json:"BlockedTags"`
	AllowedTags                      []string `json:"AllowedTags"`
	EnableUserPreferenceAccess       bool     `json:"EnableUserPreferenceAccess"`
	AccessSchedules                  []any    `json:"AccessSchedules"`
	BlockUnratedItems                []string `json:"BlockUnratedItems"`
	EnableRemoteControlOfOtherUsers  bool     `json:"EnableRemoteControlOfOtherUsers"`
	EnableSharedDeviceControl        bool     `json:"EnableSharedDeviceControl"`
	EnableRemoteAccess               bool     `json:"EnableRemoteAccess"`
	EnableLiveTvManagement           bool     `json:"EnableLiveTvManagement"`
	EnableLiveTvAccess               bool     `json:"EnableLiveTvAccess"`
	EnableMediaPlayback              bool     `json:"EnableMediaPlayback"`
	EnableAudioPlaybackTranscoding   bool     `json:"EnableAudioPlaybackTranscoding"`
	EnableVideoPlaybackTranscoding   bool     `json:"EnableVideoPlaybackTranscoding"`
	EnablePlaybackRemuxing           bool     `json:"EnablePlaybackRemuxing"`
	ForceRemoteSourceTranscoding     bool     `json:"ForceRemoteSourceTranscoding"`
	EnableContentDeletion            bool     `json:"EnableContentDeletion"`
	EnableContentDeletionFromFolders []string `json:"EnableContentDeletionFromFolders"`
	EnableContentDownloading         bool     `json:"EnableContentDownloading"`
	EnableSyncTranscoding            bool     `json:"EnableSyncTranscoding"`
	EnableMediaConversion            bool     `json:"EnableMediaConversion"`
	EnabledDevices                   []string `json:"EnabledDevices"`
	EnableAllDevices                 bool     `json:"EnableAllDevices"`
	EnabledChannels                  []string `json:"EnabledChannels"`
	EnableAllChannels                bool     `json:"EnableAllChannels"`
	EnabledFolders                   []string `json:"EnabledFolders"`
	EnableAllFolders                 bool     `json:"EnableAllFolders"`
	InvalidLoginAttemptCount         int      `json:"InvalidLoginAttemptCount"`
	LoginAttemptsBeforeLockout       int      `json:"LoginAttemptsBeforeLockout"`
	MaxActiveSessions                int      `json:"MaxActiveSessions"`
	EnablePublicSharing              bool     `json:"EnablePublicSharing"`
	BlockedMediaFolders              []string `json:"BlockedMediaFolders"`
	BlockedChannels                  []string `json:"BlockedChannels"`
	RemoteClientBitrateLimit         int      `json:"RemoteClientBitrateLimit"`
	AuthenticationProviderID         string   `json:"AuthenticationProviderId"`
	PasswordResetProviderID          string   `json:"PasswordResetProviderId"`
	SyncPlayAccess                   string   `json:"SyncPlayAccess"`
}

type UserDto struct {
	Name                      string            `json:"Name"`
	ServerID                  string            `json:"ServerId"`
	ServerName                string            `json:"ServerName"`
	ID                        string            `json:"Id"`
	HasPassword               bool              `json:"HasPassword"`
	HasConfiguredPassword     bool              `json:"HasConfiguredPassword"`
	HasConfiguredEasyPassword bool              `json:"HasConfiguredEasyPassword"`
	EnableAutoLogin           bool              `json:"EnableAutoLogin"`
	LastLoginDate             *time.Time        `json:"LastLoginDate"`
	LastActivityDate          *time.Time        `json:"LastActivityDate"`
	Configuration             UserConfiguration `json:"Configuration"`
	Policy                    UserPolicy        `json:"Policy"`
}

type SessionInfoDto struct {
	ID                    string    `json:"Id"`
	UserID                string    `json:"UserId"`
	UserName              string    `json:"UserName"`
	Client                string    `json:"Client"`
	DeviceName            string    `json:"DeviceName"`
	DeviceID              string    `json:"DeviceId"`
	ApplicationVersion    string    `json:"ApplicationVersion"`
	ServerID              string    `json:"ServerId"`
	LastActivityDate      time.Time `json:"LastActivityDate"`
	LastPlaybackCheckIn   time.Time `json:"LastPlaybackCheckIn"`
	IsActive              bool      `json:"IsActive"`
	SupportsMediaControl  bool      `json:"SupportsMediaControl"`
	SupportsRemoteControl bool      `json:"SupportsRemoteControl"`
	HasCustomDeviceName   bool      `json:"HasCustomDeviceName"`
	PlayableMediaTypes    []string  `json:"PlayableMediaTypes"`
	SupportedCommands     []string  `json:"SupportedCommands"`
	AdditionalUsers       []any     `json:"AdditionalUsers"`
}

type AuthenticationResult struct {
	User        UserDto        `json:"User"`
	SessionInfo SessionInfoDto `json:"SessionInfo"`
	AccessToken string         `json:"AccessToken"`
	ServerID    string         `json:"ServerId"`
}

type QuickConnectResult struct {
	Authenticated bool      `json:"Authenticated"`
	Secret        string    `json:"Secret"`
	Code          string    `json:"Code"`
	DeviceID      string    `json:"DeviceId"`
	DeviceName    string    `json:"DeviceName"`
	AppName       string    `json:"AppName"`
	AppVersion    string    `json:"AppVersion"`
	DateAdded     time.Time `json:"DateAdded"`
}

func newUserDto(u *models.User, serverID, serverName string) UserDto {
	return UserDto{
		Name:                  u.Name,
		ServerID:              serverID,
		ServerName:            serverName,
		ID:                    guid(u.ID),
		HasPassword:           true,
		HasConfiguredPassword: true,
		LastLoginDate:         u.LastLoginAt,
		LastActivityDate:      u.LastActivityAt,
		Configuration: UserConfiguration{
			PlayDefaultAudioTrack:      true,
			GroupedFolders:             []string{},
			SubtitleMode:               "Default",
			OrderedViews:               []string{},
			LatestItemsExcludes:        []string{},
			MyMediaExcludes:            []string{},
			HidePlayedInLatest:         true,
			RememberAudioSelections:    true,
			RememberSubtitleSelections: true,
			EnableNextEpisodeAutoPlay:  true,
		},
		Policy: UserPolicy{
			IsAdministrator:                  u.IsAdmin,
			EnableCollectionManagement:       u.IsAdmin,
			EnableSubtitleManagement:         u.IsAdmin,
			EnableLyricManagement:            u.IsAdmin,
			BlockedTags:                      []string{},
			AllowedTags:                      []string{},
			EnableUserPreferenceAccess:       true,
			AccessSchedules:                  []any{},
			BlockUnratedItems:                []string{},
			EnableRemoteControlOfOtherUsers:  u.IsAdmin,
			EnableSharedDeviceControl:        true,
			EnableRemoteAccess:               true,
			EnableLiveTvManagement:           u.IsAdmin,
			EnableLiveTvAccess:               true,
			EnableMediaPlayback:              true,
			EnableAudioPlaybackTranscoding:   true,
			EnableVideoPlaybackTranscoding:   true,
			EnablePlaybackRemuxing:           true,
			EnableContentDeletion:            u.IsAdmin,
			EnableContentDeletionFromFolders: []string{},
			EnableContentDownloading:         true,
			EnableSyncTranscoding:            true,
			EnableMediaConversion:            true,
			EnabledDevices:                   []string{},
			EnableAllDevices:                 true,
			EnabledChannels:                  []string{},
			EnableAllChannels:                true,
			EnabledFolders:                   []string{},
			EnableAllFolders:                 true,
			LoginAttemptsBeforeLockout:       -1,
			EnablePublicSharing:              true,
			BlockedMediaFolders:              []string{},
			BlockedChannels:                  []string{},
			AuthenticationProviderID:         "Jellyfin.Server.Implementations.Users.DefaultAuthenticationProvider",
			PasswordResetProviderID:          "Jellyfin.Server.Implementations.Users.DefaultPasswordResetProvider",
			SyncPlayAccess:                   "CreateAndJoinGroups",
		},
	}
}

func newSessionInfo(s *models.Session, u *models.User, serverID string) SessionInfoDto {
	return SessionInfoDto{
		ID:                  guid(s.ID),
		UserID:              guid(u.ID),
		UserName:            u.Name,
		Client:              s.Client,
		DeviceName:          s.DeviceName,
		DeviceID:            s.DeviceID,
		ApplicationVersion:  s.AppVersion,
		ServerID:            serverID,
		LastActivityDate:    s.LastActivityAt,
		LastPlaybackCheckIn: time.Time{},
		IsActive:            true,
		PlayableMediaTypes:  []string{},
		SupportedCommands:   []string{},
		AdditionalUsers:     []any{},
	}
}
