package config

const (
	CookieSessionName = "gonet_auth"
	LenOTP             = 8
	ExpOTP             = "15m"
	BodySizeJSON int64 = 1048576
	TimeNowFmt         = "strftime('%Y-%m-%dT%H:%M:%SZ', 'now')"
	ExpSession         = "720h" // 30 days = 720h
	SessionTable       = "sessions"
	UserTable          = "gonet_auth"
)
