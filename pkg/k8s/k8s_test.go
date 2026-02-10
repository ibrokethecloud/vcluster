package k8s

import (
	"fmt"
	"testing"

	vclusterconfig "github.com/loft-sh/vcluster/config"
	"github.com/stretchr/testify/require"
)

const templateContents = `apiVersion: v1
        kind: Namespace
        metadata:
          name: cattle-system
        ---
        apiVersion: v1
        kind: Namespace
        metadata:
          name: cert-manager
          labels:
            certmanager.k8s.io/disable-validation: "true"
        ---
        apiVersion: helm.cattle.io/v1
        kind: HelmChart
        metadata:
          name: cert-manager
          namespace: kube-system
        spec:
          targetNamespace: cert-manager
          repo: https://charts.jetstack.io
          chart: cert-manager
          version: v1.5.1
          helmVersion: v3
          set:
            installCRDs: "true"
        ---
        apiVersion: helm.cattle.io/v1
        kind: HelmChart
        metadata:
          name: rancher
          namespace: kube-system
        spec:
          targetNamespace: cattle-system
          repo: https://releases.rancher.com/server-charts/latest
          chart: rancher
          version: {{ .rancherVersion }}
          set:
            ingress.tls.source: rancher
            hostname: {{ .Values.global.hostname }}
            replicas: 1
            global.cattle.psp.enabled: "false"
            bootstrapPassword: {{ .global.bootstrapPassword }}
          helmVersion: v3`

func Test_ExecTemplate(t *testing.T) {
	config := &vclusterconfig.Config{
		Global: map[string]string{
			"hostname":          "demo",
			"rancherVersion":    "v2.12.0",
			"bootstrapPassword": "password",
		},
	}
	assert := require.New(t)
	result, err := ExecTemplate(templateContents, "demo", "default", config)
	assert.NoError(err)
	fmt.Println(string(result))
}
