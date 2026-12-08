package accesscheck

const accessProviderType = "vercel"

type accessConfig struct {
	ApiAccessToken string `json:"apiAccessToken"`
	TeamId         string `json:"teamId,omitempty"`
}
