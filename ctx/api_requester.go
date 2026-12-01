package ctx

import (
	"context"
	"net/http"
)

type skipHeaderKey struct{}

func SetHTTPRequestHeader(r *http.Request) {
	mt := Get(r.Context())
	r.Header.Set("X-Request-ID", mt.ReqId)
	r.Header.Set("X-Request-User", mt.ReqUser)
	r.Header.Set("X-Api-Key", mt.ApiKey)
	r.Header.Set("Authorization", mt.Authorization)
	r.Header.Set("X-Path-Gateway", mt.PathGateway)
	r.Header.Set("X-Request-Kode-Region", mt.ReqKodeRegion)
	r.Header.Set("X-Request-Kode-MainUker", mt.ReqKodeMainUker)
	r.Header.Set("X-Request-Jenis-Uker", mt.ReqJenisUker)
	r.Header.Set("X-Request-Nama-Uker", mt.ReqNamaUker)
	r.Header.Set("X-Request-Kode-Uker", mt.ReqKodeUker)
	r.Header.Set("X-Request-Nama-Jabatan", mt.ReqNamaJabatan)
	r.Header.Set("X-Request-Kode-Jabatan", mt.ReqKodeJabatan)
	r.Header.Set("X-Request-Nama", mt.ReqNama)
	r.Header.Set("X-Request-Tags", mt.ReqTags)
	r.Header.Set("X-Version-App", mt.VersionApp)
	r.Header.Set("X-App", mt.App)
	r.Header.Set("X-Device-ID", mt.DeviceId)
	r.Header.Set("X-Request-From", mt.RequestFrom)
	r.Header.Set("X-Forwarded-For", mt.ForwardedFor)
	r.Header.Set("Cache-Control", mt.CacheControl)
	r.Header.Set("User-Agent", mt.UserAgent)
	r.Header.Set("X-Request-Uid-Las", mt.Uid)
	r.Header.Set("X-Request-Fid-Role", mt.FidRole)
	r.Header.Set("X-Request-Uker-Commercial", mt.UkerCommercial)
	r.Header.Set("X-Request-Uker-Commercial-Desc", mt.UkerCommercialDesc)
	r.Header.Set("X-Request-Floor-Commercial", mt.FloorCommercial)
	r.Header.Set("X-Request-Floor-Commercial-Desc", mt.FloorCommercialDesc)
	r.Header.Set("X-Request-IP", mt.ReqIP)
	r.Header.Set("X-Request-Phone", mt.ReqPhone)
	r.Header.Set("X-Request-Email", mt.ReqEmail)
	r.Header.Set("X-Request-Nip", mt.ReqNip)
	r.Header.Set("X-Request-Role", mt.ReqRole)
	r.Header.Set("X-Request-Uker-Supervised", mt.ReqUkerSupervised)
	r.Header.Set("X-Request-Kode-Org-Jabatan", mt.ReqKodeOrgJabatan)
	r.Header.Set("X-Request-Nama-Org-Jabatan", mt.ReqNamaOrgJabatan)
	r.Header.Set("X-Request-Kode-Cost-Center", mt.ReqKodeCostCenter)
	r.Header.Set("X-Request-Nama-Cost-Center", mt.ReqNamaCostCenter)
	r.Header.Set("X-Request-Kode-Org-Unit", mt.ReqKodeOrgUnit)
	r.Header.Set("X-Request-Nama-Org-Unit", mt.ReqNamaOrgUnit)
	r.Header.Set("X-Request-Level-Uker", mt.ReqLevelUker)
	r.Header.Set("X-Build-Version", mt.BuildVersion)
	r.Header.Set("X-Source", mt.Source)
}

func WithSkipContextHeaders(ctx context.Context) context.Context {
	return context.WithValue(ctx, skipHeaderKey{}, true)
}

func ShouldSkipContextHeaders(ctx context.Context) bool {
	skip, _ := ctx.Value(skipHeaderKey{}).(bool)
	return skip
}
