{{/* Multi-platform image index shared by both cert-manager hooks. */}}
{{- define "optipod.certManager.hookImage" -}}
curlimages/curl:8.10.1@sha256:d9b4541e214bcd85196d6e92e2753ac6d0ea699f0af5741f8c6cccbfcf00ef4b{{/* pragma: allowlist secret */}}
{{- end }}

{{/*
Pin the checksums from https://dl.k8s.io/release/<version>/bin/linux/<arch>/kubectl.sha256
in the chart so the download cannot supply its own expected checksum.
*/}}
{{- define "optipod.certManager.downloadKubectl" -}}
KUBECTL_VERSION={{ . }}
{{- if eq . "v1.31.0" }}
sha_amd64=7c27adc64a84d1c0cc3dcf7bf4b6e916cc00f3f576a2dbac51b318d926032437{{/* pragma: allowlist secret */}}
sha_arm64=f42832db7d77897514639c6df38214a6d8ae1262ee34943364ec1ffaee6c009c{{/* pragma: allowlist secret */}}
{{- else if eq . "v1.34.1" }}
sha_amd64=7721f265e18709862655affba5343e85e1980639395d5754473dafaadcaa69e3{{/* pragma: allowlist secret */}}
sha_arm64=420e6110e3ba7ee5a3927b5af868d18df17aae36b720529ffa4e9e945aa95450{{/* pragma: allowlist secret */}}
{{- else }}
{{- fail "Missing kubectl checksums" }}
{{- end }}
case "$(uname -m)" in
  x86_64|amd64)
    arch=amd64
    checksum=$sha_amd64
    ;;
  aarch64|arm64)
    arch=arm64
    checksum=$sha_arm64
    ;;
  *)
    echo "Unsupported kubectl architecture: $(uname -m)" >&2
    exit 1
    ;;
esac
echo "Downloading kubectl ${KUBECTL_VERSION} for linux/${arch}..."
curl --proto '=https' --proto-redir '=https' -fsSL -o /tmp/kubectl \
  "https://dl.k8s.io/release/${KUBECTL_VERSION}/bin/linux/${arch}/kubectl"
printf '%s  /tmp/kubectl\n' "$checksum" | sha256sum -c -
chmod +x /tmp/kubectl
{{- end }}
