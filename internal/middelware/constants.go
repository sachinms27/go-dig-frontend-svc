package middleware

type (
	// CustomKey is used to refer to the context key that stores custom values of this api to avoid overwrites
	CustomKey string
)

const (
	// LookupSvcClientConnKey refers to the context key that stores the lookup service client connectionp pool
	LookupSvcClientConnKey CustomKey = "lookupConn"

	// LookupDnsRequestKey refers to the context key that stores the lookup request meta-data
	LookupDnsRequestKey CustomKey = "lookupRequest"

	// DbClientKey refers to the context key that stores the DB client connection
	DbClientKey CustomKey = "dbClient"

	// LoggerKey refers to the context key that stores the logger interface
	LoggerKey CustomKey = "logger"

	// LastQueryTimeStampKey refers to the context key that stores the time stamp of the last dns query
	LastQueryTimeStampKey CustomKey = "since"
)
