// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package apploadbalancerlog // import "github.com/open-telemetry/opentelemetry-collector-contrib/extension/encoding/googlecloudlogentryencodingextension/internal/apploadbalancerlog"

import (
	"fmt"

	gojson "github.com/goccy/go-json"
	"go.opentelemetry.io/collector/pdata/pcommon"
	conventions "go.opentelemetry.io/otel/semconv/v1.43.0"

	"github.com/open-telemetry/opentelemetry-collector-contrib/extension/encoding/googlecloudlogentryencodingextension/internal/shared"
)

const (
	GlobalAppLoadBalancerLogSuffix   = "requests"
	RegionalAppLoadBalancerLogSuffix = "loadbalancing.googleapis.com%2Fexternal_regional_requests"

	loadBalancerLogType = "type.googleapis.com/google.cloud.loadbalancing.type.LoadBalancerLogEntry"

	// gcpLoadBalancingStatusDetails holds a textual description of the response code
	gcpLoadBalancingStatusDetails = "gcp.load_balancing.status.details"
	// gcpLoadBalancingScheme holds a string that describes which load balancing scheme was used to route the request.
	gcpLoadBalancingScheme = "gcp.load_balancing.scheme"
	// gcpLoadBalancingBackendTargetProjectNumber holds the project number of the backend target
	gcpLoadBalancingBackendTargetProjectNumber = "gcp.load_balancing.backend_target_project_number"

	// Request Metadata fields
	// gcpLoadBalancingProxyStatus holds why the internal Application Load Balancer returned an HTTP error code.
	gcpLoadBalancingProxyStatus = "gcp.load_balancing.proxy_status"
	// gcpLoadBalancingOverrideResponseCode holds the override response code applied to the response sent to the client.
	gcpLoadBalancingOverrideResponseCode = "gcp.load_balancing.override_response_code"
	// gcpLoadBalancingErrorService holds the backend service that provided the custom error response.
	gcpLoadBalancingErrorService = "gcp.load_balancing.error_service"
	// gcpLoadBalancingCacheID holds the cache ID used by the load balancer.
	gcpLoadBalancingCacheID = "gcp.load_balancing.cache.id"
	// gcpLoadBalancingCacheDecision holds the cache decision made by the load balancer.
	gcpLoadBalancingCacheDecision = "gcp.load_balancing.cache.decision"
	// gcpLoadBalancingBackendNetworkName specifies the VPC network of the backend.
	gcpLoadBalancingBackendNetworkName = "gcp.load_balancing.backend_network_name"
	// gcpLoadBalancingCachePolicySource holds the source of the cache policy applied to the request.
	gcpLoadBalancingCachePolicySource = "gcp.load_balancing.cache.policy_source"

	// Service extension information
	// gcpLoadBalancingServiceExtensionInfo holds a list with the result of each service extension that processed the request.
	gcpLoadBalancingServiceExtensionInfo = "gcp.load_balancing.service_extension_info"
	// gcpLoadBalancingServiceExtensionName holds the name of the extension.
	gcpLoadBalancingServiceExtensionName = "extension"
	// gcpLoadBalancingServiceExtensionChain holds the name of the extension chain.
	gcpLoadBalancingServiceExtensionChain = "chain"
	// gcpLoadBalancingServiceExtensionResource holds the full resource name of the extension.
	gcpLoadBalancingServiceExtensionResource = "resource"
	// gcpLoadBalancingServiceExtensionBackendTargetName holds the name of the backend target of the extension.
	gcpLoadBalancingServiceExtensionBackendTargetName = "backend_target_name"
	// gcpLoadBalancingServiceExtensionBackendTargetType holds the type of the backend target of the extension.
	gcpLoadBalancingServiceExtensionBackendTargetType = "backend_target_type"
	// gcpLoadBalancingServiceExtensionGrpcStatus holds the gRPC status of the call to the extension.
	gcpLoadBalancingServiceExtensionGrpcStatus = "grpc_status"
	// gcpLoadBalancingServiceExtensionFailedOpen is true if the extension failed and the request continued.
	gcpLoadBalancingServiceExtensionFailedOpen = "failed_open"
	// gcpLoadBalancingServiceExtensionProcessing holds a list with the details of each processing event.
	gcpLoadBalancingServiceExtensionProcessing = "per_processing_request_info"
	// gcpLoadBalancingServiceExtensionEventType holds the type of the processing event.
	gcpLoadBalancingServiceExtensionEventType = "event_type"
	// gcpLoadBalancingServiceExtensionLatency holds the latency of the processing event in seconds.
	gcpLoadBalancingServiceExtensionLatency = "latency"
	// gcpLoadBalancingServiceExtensionProcessingEffect holds the effect of the processing event on the request.
	gcpLoadBalancingServiceExtensionProcessingEffect = "processing_effect"

	// Security/Authentication information
	// gcpLoadBalancingAuthzPolicyInfo stores information of the overall authorization policy result.
	gcpLoadBalancingAuthzPolicyInfoResult = "gcp.load_balancing.authz_policy_info.result"
	// gcpLoadBalancingAuthzPolicyInfoPolicies holds the list of policies that match the request.
	gcpLoadBalancingAuthzPolicyInfoPolicies = "gcp.load_balancing.authz_policy_info.policies"
	// gcpLoadBalancingAuthzPolicyName holds the name of the authorization policy.
	gcpLoadBalancingAuthzPolicyName = "name"
	// gcpLoadBalancingAuthzPolicyResult holds the result of the authorization policy.
	gcpLoadBalancingAuthzPolicyResult = "result"
	// gcpLoadBalancingAuthzPolicyDetails holds the details of the authorization policy.
	gcpLoadBalancingAuthzPolicyDetails = "details"
	// gcpLoadBalancingTLSInfo specifies the TLS metadata for the connection between the client and the load balancer
	gcpLoadBalancingTLSInfo = "gcp.load_balancing.tls_info"
	// gcpLoadBalancingTLSEarlyDataRequest specifies if the request includes early data in the TLS handshake.
	gcpLoadBalancingTLSEarlyDataRequest = "tls.early_data_request"
	// gcpLoadBalancingMtlsInfo specifies the mTLS metadata for the connection between the client and the load balancer.
	gcpLoadBalancingMtlsInfo = "gcp.load_balancing.mtls"
	// gcpLoadBalancingMtlsClientCertPresent is true if the client has provided a certificate during the TLS handshake.
	gcpLoadBalancingMtlsClientCertPresent = "mtls.client_cert.present"
	// gcpLoadBalancingMtlsClientCertChainVerified is true if the client certificate chain is verified against a configured TrustStore
	gcpLoadBalancingMtlsClientCertChainVerified = "mtls.client_cert.chain_verified"
	// gcpLoadBalancingMtlsClientCertError holds the predefined string representing the error conditions.
	gcpLoadBalancingMtlsClientCertError = "mtls.client_cert.error"
	// gcpLoadBalancingMtlsClientCertSerialNumber holds The serial number of the client certificate
	gcpLoadBalancingMtlsClientCertSerialNumber = "mtls.client_cert.serial_number"
	// gcpLoadBalancingMtlsClientCertSpiffeID holds the The SPIFFE ID from the subject alternative name (SAN) field.
	gcpLoadBalancingMtlsClientCertSpiffeID = "mtls.client_cert.spiffe_id"
	// gcpLoadBalancingMtlsClientCertURISans holds the comma-separated Base64-encoded list of the SAN extensions of type URI.
	gcpLoadBalancingMtlsClientCertURISans = "mtls.client_cert.uri_sans"
	// gcpLoadBalancingMtlsClientCertDnsnameSans holds the comma-separated Base64-encoded list of the SAN extensions of type DNSName.
	gcpLoadBalancingMtlsClientCertDnsnameSans = "mtls.client_cert.dnsname_sans"
	// gcpLoadBalancingMtlsClientCertLeaf holds the client leaf certificate for an established mTLS connection where the certificate passed validation.
	gcpLoadBalancingMtlsClientCertLeaf = "mtls.client_cert.leaf"
)

type loadbalancerlog struct {
	Type string `json:"@type"`

	// Request Metadata fields
	StatusDetails              string   `json:"statusDetails"`
	RemoteIP                   string   `json:"remoteIp"`
	BackendTargetProjectNumber string   `json:"backendTargetProjectNumber"`
	ProxyStatus                string   `json:"proxyStatus"`
	OverrideResponseCode       *int64   `json:"overrideResponseCode"`
	LoadBalancingScheme        string   `json:"loadBalancingScheme"`
	ErrorService               string   `json:"errorService"`
	BackendNetworkName         string   `json:"backendNetworkName"`
	CacheID                    string   `json:"cacheId"`
	CacheDecision              []string `json:"cacheDecision"`
	CachePolicySource          string   `json:"cachePolicySource"`

	ServiceExtensionInfo []serviceExtensionInfo `json:"serviceExtensionInfo"`

	// Security/Authentication information
	AuthzPolicyInfo *authzPolicyInfo `json:"authzPolicyInfo"`
	TLSInfo         *tlsInfo         `json:"tls"`
	MtlsInfo        *mtlsInfo        `json:"mtls"`

	// ToDo: Add support for OrcaLoadReport

	// Embed Cloud Armor log fields
	armorlog
}

type serviceExtensionInfo struct {
	Extension                string                     `json:"extension"`
	Chain                    string                     `json:"chain"`
	Resource                 string                     `json:"resource"`
	BackendTargetName        string                     `json:"backendTargetName"`
	BackendTargetType        string                     `json:"backendTargetType"`
	GrpcStatus               string                     `json:"grpcStatus"`
	FailedOpen               *bool                      `json:"failedOpen"`
	PerProcessingRequestInfo []perProcessingRequestInfo `json:"perProcessingRequestInfo"`
}

type perProcessingRequestInfo struct {
	EventType        string `json:"eventType"`
	Latency          string `json:"latency"`
	ProcessingEffect string `json:"processingEffect"`
}

type authzPolicyInfo struct {
	OverallResult string       `json:"result"`
	Policies      []policyInfo `json:"policies"`
}

type policyInfo struct {
	Name    string `json:"name"`
	Result  string `json:"result"`
	Details string `json:"details"`
}

type tlsInfo struct {
	EarlyDataRequest *bool  `json:"earlyDataRequest"`
	Protocol         string `json:"protocol"`
	Cipher           string `json:"cipher"`
}

type mtlsInfo struct {
	ClientCertPresent           *bool  `json:"clientCertPresent"`
	ClientCertChainVerified     *bool  `json:"clientCertChainVerified"`
	ClientCertError             string `json:"clientCertError"`
	ClientCertSha256Fingerprint string `json:"clientCertSha256Fingerprint"`
	ClientCertSerialNumber      string `json:"clientCertSerialNumber"`
	ClientCertValidStartTime    string `json:"clientCertValidStartTime"`
	ClientCertValidEndTime      string `json:"clientCertValidEndTime"`
	ClientCertSpiffeID          string `json:"clientCertSpiffeId"`
	ClientCertURISans           string `json:"clientCertURISans"`
	ClientCertDnsnameSans       string `json:"clientCertDnsnameSans"`
	ClientCertIssuerDn          string `json:"clientCertIssuerDn"`
	ClientCertSubjectDn         string `json:"clientCertSubjectDn"`
	ClientCertLeaf              string `json:"clientCertLeaf"`
	ClientCertChain             string `json:"clientCertChain"`
}

func isValid(log *loadbalancerlog) error {
	if log.Type != loadBalancerLogType {
		return fmt.Errorf("expected @type to be %s, got %s", loadBalancerLogType, log.Type)
	}
	return nil
}

func handleRequestMetadata(log *loadbalancerlog, attr pcommon.Map) error {
	if _, err := shared.PutStrIfNotPresent(string(conventions.NetworkPeerAddressKey), log.RemoteIP, attr); err != nil {
		return fmt.Errorf("error setting security policy attribute: %w", err)
	}

	shared.PutStr(gcpLoadBalancingStatusDetails, log.StatusDetails, attr)
	shared.PutStr(gcpLoadBalancingBackendTargetProjectNumber, log.BackendTargetProjectNumber, attr)
	shared.PutStr(gcpLoadBalancingProxyStatus, log.ProxyStatus, attr)
	shared.PutInt(gcpLoadBalancingOverrideResponseCode, log.OverrideResponseCode, attr)
	shared.PutStr(gcpLoadBalancingScheme, log.LoadBalancingScheme, attr)
	shared.PutStr(gcpLoadBalancingErrorService, log.ErrorService, attr)
	shared.PutStr(gcpLoadBalancingBackendNetworkName, log.BackendNetworkName, attr)
	shared.PutStr(gcpLoadBalancingCacheID, log.CacheID, attr)
	shared.PutStr(gcpLoadBalancingCachePolicySource, log.CachePolicySource, attr)

	if len(log.CacheDecision) > 0 {
		cacheDecisions := attr.PutEmptySlice(gcpLoadBalancingCacheDecision)
		for _, decision := range log.CacheDecision {
			cacheDecisions.AppendEmpty().SetStr(decision)
		}
	}
	return nil
}

func handleServiceExtensionInfo(extensions []serviceExtensionInfo, attr pcommon.Map) error {
	if len(extensions) == 0 {
		return nil
	}
	extensionsSlice := attr.PutEmptySlice(gcpLoadBalancingServiceExtensionInfo)
	for i := range extensions {
		ext := &extensions[i]
		extMap := extensionsSlice.AppendEmpty().SetEmptyMap()
		shared.PutStr(gcpLoadBalancingServiceExtensionName, ext.Extension, extMap)
		shared.PutStr(gcpLoadBalancingServiceExtensionChain, ext.Chain, extMap)
		shared.PutStr(gcpLoadBalancingServiceExtensionResource, ext.Resource, extMap)
		shared.PutStr(gcpLoadBalancingServiceExtensionBackendTargetName, ext.BackendTargetName, extMap)
		shared.PutStr(gcpLoadBalancingServiceExtensionBackendTargetType, ext.BackendTargetType, extMap)
		shared.PutStr(gcpLoadBalancingServiceExtensionGrpcStatus, ext.GrpcStatus, extMap)
		shared.PutBool(gcpLoadBalancingServiceExtensionFailedOpen, ext.FailedOpen, extMap)

		if len(ext.PerProcessingRequestInfo) == 0 {
			continue
		}
		processingSlice := extMap.PutEmptySlice(gcpLoadBalancingServiceExtensionProcessing)
		for _, info := range ext.PerProcessingRequestInfo {
			infoMap := processingSlice.AppendEmpty().SetEmptyMap()
			shared.PutStr(gcpLoadBalancingServiceExtensionEventType, info.EventType, infoMap)
			shared.PutStr(gcpLoadBalancingServiceExtensionProcessingEffect, info.ProcessingEffect, infoMap)
			if err := shared.PutDurationAsSeconds(gcpLoadBalancingServiceExtensionLatency, info.Latency, infoMap); err != nil {
				return fmt.Errorf("invalid latency of service extension %q: %w", ext.Extension, err)
			}
		}
	}
	return nil
}

func handleAuthzPolicyInfo(authzPolicyInfo *authzPolicyInfo, attr pcommon.Map) {
	if authzPolicyInfo == nil {
		return
	}
	shared.PutStr(gcpLoadBalancingAuthzPolicyInfoResult, authzPolicyInfo.OverallResult, attr)

	if len(authzPolicyInfo.Policies) > 0 {
		policiesSlice := attr.PutEmptySlice(gcpLoadBalancingAuthzPolicyInfoPolicies)
		for _, policy := range authzPolicyInfo.Policies {
			policyMap := policiesSlice.AppendEmpty().SetEmptyMap()
			shared.PutStr(gcpLoadBalancingAuthzPolicyName, policy.Name, policyMap)
			shared.PutStr(gcpLoadBalancingAuthzPolicyResult, policy.Result, policyMap)
			shared.PutStr(gcpLoadBalancingAuthzPolicyDetails, policy.Details, policyMap)
		}
	}
}

func handleTLSInfo(tlsInfo *tlsInfo, attr pcommon.Map) {
	if tlsInfo == nil {
		return
	}
	tlsMap := attr.PutEmptyMap(gcpLoadBalancingTLSInfo)
	shared.PutBool(gcpLoadBalancingTLSEarlyDataRequest, tlsInfo.EarlyDataRequest, tlsMap)
	shared.PutStr(string(conventions.TLSProtocolNameKey), tlsInfo.Protocol, tlsMap)
	shared.PutStr(string(conventions.TLSCipherKey), tlsInfo.Cipher, tlsMap)
}

func handleMtlsInfo(mtlsInfo *mtlsInfo, attr pcommon.Map) {
	if mtlsInfo == nil {
		return
	}

	mtlsMap := attr.PutEmptyMap(gcpLoadBalancingMtlsInfo)
	shared.PutBool(gcpLoadBalancingMtlsClientCertPresent, mtlsInfo.ClientCertPresent, mtlsMap)
	shared.PutBool(gcpLoadBalancingMtlsClientCertChainVerified, mtlsInfo.ClientCertChainVerified, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertError, mtlsInfo.ClientCertError, mtlsMap)
	shared.PutStr(string(conventions.TLSClientHashSha256Key), mtlsInfo.ClientCertSha256Fingerprint, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertSerialNumber, mtlsInfo.ClientCertSerialNumber, mtlsMap)
	shared.PutStr(string(conventions.TLSClientNotBeforeKey), mtlsInfo.ClientCertValidStartTime, mtlsMap)
	shared.PutStr(string(conventions.TLSClientNotAfterKey), mtlsInfo.ClientCertValidEndTime, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertSpiffeID, mtlsInfo.ClientCertSpiffeID, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertURISans, mtlsInfo.ClientCertURISans, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertDnsnameSans, mtlsInfo.ClientCertDnsnameSans, mtlsMap)
	shared.PutStr(string(conventions.TLSClientIssuerKey), mtlsInfo.ClientCertIssuerDn, mtlsMap)
	shared.PutStr(string(conventions.TLSClientSubjectKey), mtlsInfo.ClientCertSubjectDn, mtlsMap)
	shared.PutStr(gcpLoadBalancingMtlsClientCertLeaf, mtlsInfo.ClientCertLeaf, mtlsMap)
	shared.PutStr(string(conventions.TLSClientCertificateChainKey), mtlsInfo.ClientCertChain, mtlsMap)
}

func ParsePayloadIntoAttributes(payload []byte, attr pcommon.Map) error {
	var log loadbalancerlog
	if err := gojson.Unmarshal(payload, &log); err != nil {
		return fmt.Errorf("failed to unmarshal Load Balancer log: %w", err)
	}

	if err := isValid(&log); err != nil {
		return err
	}

	if err := handleRequestMetadata(&log, attr); err != nil {
		return fmt.Errorf("error handling request metadata: %w", err)
	}

	if err := handleServiceExtensionInfo(log.ServiceExtensionInfo, attr); err != nil {
		return fmt.Errorf("error handling service extension info: %w", err)
	}

	handleAuthzPolicyInfo(log.AuthzPolicyInfo, attr)
	handleTLSInfo(log.TLSInfo, attr)
	handleMtlsInfo(log.MtlsInfo, attr)

	// Handle embedded Armor log fields
	if err := handleArmorLogAttributes(&log.armorlog, attr); err != nil {
		return fmt.Errorf("error handling embedded Armor log fields: %w", err)
	}

	return nil
}
