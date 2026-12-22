// Copyright 2026 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"github.com/prometheus/client_golang/prometheus"

	"github.com/prometheus-community/ipmi_exporter/freeipmi"
)

const ConfigCollectorName CollectorName = "config"

var configInfoDesc = prometheus.NewDesc(
	prometheus.BuildFQName(namespace, "config", "info"),
	"BMC LAN IP and MAC addresses.",
	[]string{"lan_ip_address", "bmc_mac_address"}, nil,
)

type ConfigCollector struct{}

func (ConfigCollector) Name() CollectorName { return ConfigCollectorName }
func (ConfigCollector) Cmd() string         { return "ipmi-config" }
func (ConfigCollector) Args() []string {
	return []string{"--checkout", "--section=Lan_Conf"}
}

func (ConfigCollector) Collect(result freeipmi.Result, ch chan<- prometheus.Metric, _ ipmiTarget) (int, error) {
	ip, mac, err := freeipmi.GetLANConfig(result)
	if err != nil {
		return 0, err
	}
	ch <- prometheus.MustNewConstMetric(configInfoDesc, prometheus.GaugeValue, 1, ip, mac)
	return 1, nil
}
