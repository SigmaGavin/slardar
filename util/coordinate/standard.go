package coordinate

const (
	StandardGPS  = Standard("WGS-84")
	StandardAmap = Standard("GCJ-02")
)

type Standard string
