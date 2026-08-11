//
// SPDX-License-Identifier: BSD-3-Clause
//

package smc

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stmcginnis/gofish/schemas"
)

var syslogBody = `{
  "@odata.type": "#Syslog.v1_0_1.Syslog",
  "@odata.id": "/redfish/v1/Managers/1/Oem/Supermicro/Syslog",
  "Id": "Syslog",
  "Name": "Syslog",
  "EnableSyslog": true,
  "SyslogServer": "localhost",
  "SyslogPortNumber": 514,
  "@odata.etag": "\"b27af6393687bb1810b00fe52874e053\""
}`

// syslogArrayBody is the form reported since BMC firmware versions Gen 13 1.10
// and Gen 14 1.08.
var syslogArrayBody = `{
  "@odata.type": "#Syslog.v1_0_2.Syslog",
  "@odata.id": "/redfish/v1/Managers/1/Oem/Supermicro/Syslog",
  "Id": "Syslog",
  "Name": "Syslog",
  "EnableSyslog": true,
  "SyslogServer": [
    {
      "ServerIP": "localhost",
      "Port": 514
    },
    {
      "ServerIP": null,
      "Port": null
    },
    {
      "ServerIP": null,
      "Port": null
    }
  ],
  "@odata.etag": "\"deb0534b5f0661ee3e0ea15dc3d6023b\""
}`

// TestSyslog tests the parsing of Syslog objects.
func TestSyslog(t *testing.T) {
	var result Syslog
	err := json.NewDecoder(strings.NewReader(syslogBody)).Decode(&result)
	if err != nil {
		t.Errorf("Error decoding JSON: %s", err)
	}

	if result.ID != "Syslog" {
		t.Errorf("Received invalid ID: %s", result.ID)
	}

	if !result.Enabled {
		t.Errorf("Invalid enable state: %t", result.Enabled)
	}

	if result.Server != "localhost" {
		t.Errorf("Invalid server: %s", result.Server)
	}

	if result.Port != 514 {
		t.Errorf("Invalid port: %d", result.Port)
	}

	if len(result.Servers) != 0 {
		t.Errorf("Expected no server list, got: %v", result.Servers)
	}
}

// TestSyslogArray tests the parsing of Syslog objects that report the syslog
// servers as an array.
func TestSyslogArray(t *testing.T) {
	var result Syslog
	err := json.NewDecoder(strings.NewReader(syslogArrayBody)).Decode(&result)
	if err != nil {
		t.Errorf("Error decoding JSON: %s", err)
	}

	if result.ID != "Syslog" {
		t.Errorf("Received invalid ID: %s", result.ID)
	}

	if !result.Enabled {
		t.Errorf("Invalid enable state: %t", result.Enabled)
	}

	if result.Server != "localhost" {
		t.Errorf("Invalid server: %s", result.Server)
	}

	if result.Port != 514 {
		t.Errorf("Invalid port: %d", result.Port)
	}

	if len(result.Servers) != 3 {
		t.Fatalf("Expected three servers, got: %v", result.Servers)
	}

	if result.Servers[0].ServerIP != "localhost" || result.Servers[0].Port != 514 {
		t.Errorf("Invalid first server: %v", result.Servers[0])
	}

	for _, server := range result.Servers[1:] {
		if server.ServerIP != "" || server.Port != 0 {
			t.Errorf("Expected unconfigured server, got: %v", server)
		}
	}
}

// TestSyslogUpdate tests the Update call.
func TestSyslogUpdate(t *testing.T) {
	var result Syslog
	err := json.NewDecoder(strings.NewReader(syslogBody)).Decode(&result)
	if err != nil {
		t.Errorf("Error decoding JSON: %s", err)
	}

	testClient := &schemas.TestClient{}
	result.SetClient(testClient)

	result.Server = "192.168.1.1"
	result.Port = 1514
	err = result.Update()
	if err != nil {
		t.Errorf("Error making Update call: %s", err)
	}

	calls := testClient.CapturedCalls()
	if len(calls) != 1 {
		t.Fatalf("Expected one call to be made, captured: %v", calls)
	}

	if !strings.Contains(calls[0].Payload, "SyslogServer:192.168.1.1") {
		t.Errorf("Unexpected update payload: %s", calls[0].Payload)
	}

	if !strings.Contains(calls[0].Payload, "SyslogPortNumber:1514") {
		t.Errorf("Unexpected update payload: %s", calls[0].Payload)
	}
}

// TestSyslogArrayUpdate tests the Update call against a service that reports
// the syslog servers as an array.
func TestSyslogArrayUpdate(t *testing.T) {
	var result Syslog
	err := json.NewDecoder(strings.NewReader(syslogArrayBody)).Decode(&result)
	if err != nil {
		t.Errorf("Error decoding JSON: %s", err)
	}

	testClient := &schemas.TestClient{}
	result.SetClient(testClient)

	result.Server = "192.168.1.1"
	result.Port = 1514
	err = result.Update()
	if err != nil {
		t.Errorf("Error making Update call: %s", err)
	}

	calls := testClient.CapturedCalls()
	if len(calls) != 1 {
		t.Fatalf("Expected one call to be made, captured: %v", calls)
	}

	// The test client records the payload as the Go representation of the
	// round-tripped JSON, so unconfigured slots show up as <nil>.
	expected := "SyslogServer:[map[Port:1514 ServerIP:192.168.1.1] " +
		"map[Port:<nil> ServerIP:<nil>] map[Port:<nil> ServerIP:<nil>]]"
	if !strings.Contains(calls[0].Payload, expected) {
		t.Errorf("Unexpected update payload: %s", calls[0].Payload)
	}

	if strings.Contains(calls[0].Payload, "SyslogPortNumber") {
		t.Errorf("Unexpected SyslogPortNumber in update payload: %s", calls[0].Payload)
	}
}

// TestSyslogArrayUpdateServers tests updating the server list directly against
// a service that reports the syslog servers as an array.
func TestSyslogArrayUpdateServers(t *testing.T) {
	var result Syslog
	err := json.NewDecoder(strings.NewReader(syslogArrayBody)).Decode(&result)
	if err != nil {
		t.Errorf("Error decoding JSON: %s", err)
	}

	testClient := &schemas.TestClient{}
	result.SetClient(testClient)

	result.Servers[1] = SyslogServer{ServerIP: "192.168.1.2", Port: 514}
	err = result.Update()
	if err != nil {
		t.Errorf("Error making Update call: %s", err)
	}

	calls := testClient.CapturedCalls()
	if len(calls) != 1 {
		t.Fatalf("Expected one call to be made, captured: %v", calls)
	}

	expected := "SyslogServer:[map[Port:514 ServerIP:localhost] " +
		"map[Port:514 ServerIP:192.168.1.2] map[Port:<nil> ServerIP:<nil>]]"
	if !strings.Contains(calls[0].Payload, expected) {
		t.Errorf("Unexpected update payload: %s", calls[0].Payload)
	}
}

// TestSyslogUpdateNoChanges tests that no call is made when nothing changed.
func TestSyslogUpdateNoChanges(t *testing.T) {
	for name, body := range map[string]string{"scalar": syslogBody, "array": syslogArrayBody} {
		t.Run(name, func(t *testing.T) {
			var result Syslog
			err := json.NewDecoder(strings.NewReader(body)).Decode(&result)
			if err != nil {
				t.Errorf("Error decoding JSON: %s", err)
			}

			testClient := &schemas.TestClient{}
			result.SetClient(testClient)

			err = result.Update()
			if err != nil {
				t.Errorf("Error making Update call: %s", err)
			}

			if calls := testClient.CapturedCalls(); len(calls) != 0 {
				t.Errorf("Expected no calls to be made, captured: %v", calls)
			}
		})
	}
}
