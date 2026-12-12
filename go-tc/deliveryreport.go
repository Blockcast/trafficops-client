package tc

/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import (
	"time"

	multicast "github.com/Blockcast/multicast-api"
)

// DeliveryReportsResponse is the type of responses from Traffic Ops to GET requests
// made to its /deliveryreports API endpoint.
type DeliveryReportsResponse struct {
	Response []DeliveryReport `json:"response"`
	Alerts
}

// DeliveryReportResponse is the type of responses from Traffic Ops to POST requests
// made to its /deliveryreports API endpoint.
type DeliveryReportResponse struct {
	Response *DeliveryReport `json:"response,omitempty"`
	Alerts
}

// DeleteResponse is the type of responses from Traffic Ops to DELETE requests.
type DeleteResponse struct {
	Alerts
}

// DeliveryReport represents a delivery report for multicast sessions
type DeliveryReport struct {
	// Embed the multicast reception report
	multicast.BlockcastReceptionReport `json:",inline"`

	// Traffic Ops specific fields
	ID          int        `json:"id" db:"id"`
	TenantID    int        `json:"tenant_id" db:"tenant_id"`
	Tenant      *string    `json:"tenant,omitempty"`
	LastUpdated *time.Time `json:"lastUpdated" db:"last_updated"`
	// TransportProtocol is the user service's transport (FLUTE / ROUTE / MOQ).
	TransportProtocol string `json:"transportProtocol" db:"transport_protocol"`
	// ServiceSessionType is the user service session's type (proxy / live / files / signaling).
	ServiceSessionType string `json:"serviceSessionType" db:"service_session_type"`
	// DeliveryServiceID is the ID of the user service's delivery service.
	DeliveryServiceID int `json:"deliveryServiceId" db:"ds_id"`
	// SessionKey identifies the multicast session and is computed on read.
	SessionKey     string           `json:"sessionKey" db:"-"`
	Metrics        *DeliveryMetrics `json:"metrics,omitempty" db:"-" xml:"-"`
	SessionMetrics *DeliveryMetrics `json:"sessionMetrics,omitempty" db:"-" xml:"-"`
	// ReceiverKey identifies one receiver join; ReceiverMetrics and ReceiverTotals sum the
	// group rows of that join. All three are computed on read.
	ReceiverKey     string           `json:"receiverKey,omitempty" db:"-" xml:"-"`
	ReceiverMetrics *DeliveryMetrics `json:"receiverMetrics,omitempty" db:"-" xml:"-"`
	ReceiverTotals  *ReceiverTotals  `json:"receiverTotals,omitempty" db:"-" xml:"-"`
}

// ReceiverTotals are the counters of every group row of one receiver join, summed.
type ReceiverTotals struct {
	Groups             uint64 `json:"groups"`
	Files              uint64 `json:"files"`
	CompleteFiles      uint64 `json:"completeFiles"`
	RcvSrcCount        uint64 `json:"rcvSrcCount"`
	RcvSrcBytes        uint64 `json:"rcvSrcBytes"`
	RcvRprCount        uint64 `json:"rcvRprCount"`
	RcvRprBytes        uint64 `json:"rcvRprBytes"`
	RprCount           uint64 `json:"rprCount"`
	RprBytes           uint64 `json:"rprBytes"`
	FecBlocksRecovered uint64 `json:"fecBlocksRecovered"`
	FecDecodeErrors    uint64 `json:"fecDecodeErrors"`
	RecoveredBytes     uint64 `json:"recoveredBytes"`
	ResendBytes        uint64 `json:"resendBytes"`
	RcvErrCount        uint64 `json:"rcvErrCount"`
	RcvErrBytes        uint64 `json:"rcvErrBytes"`
	DupErrCount        uint64 `json:"dupErrCount"`
	DupErrBytes        uint64 `json:"dupErrBytes"`
	HitBytes           uint64 `json:"hitBytes"`
	MissBytes          uint64 `json:"missBytes"`
}

// DeliveryMetrics are percentages of one receiver's, or one session's, delivery.
type DeliveryMetrics struct {
	CompletedBytes                uint64   `json:"completedBytes"`
	MulticastShare                *float64 `json:"multicastShare"`
	MulticastRepair               *float64 `json:"multicastRepair"`
	UnicastRepair                 *float64 `json:"unicastRepair"`
	CacheHitPercent               *float64 `json:"cacheHitPercent"`
	CompletionPercent             *float64 `json:"completionPercent"`
	FirstPassUpperBound           bool     `json:"firstPassUpperBound"`
	RepairIncludesIncompleteFiles bool     `json:"repairIncludesIncompleteFiles"`
}
