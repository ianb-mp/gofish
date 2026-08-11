//
// SPDX-License-Identifier: BSD-3-Clause
//

package smc

import (
	"bytes"
	"encoding/json"
	"slices"

	"github.com/stmcginnis/gofish/schemas"
)

// SyslogServer is a single syslog destination. Since BMC firmware versions
// Gen 13 1.10 and Gen 14 1.08 the service reports SyslogServer as an array of
// these objects rather than a single server address, with unconfigured slots
// reported as null members.
type SyslogServer struct {
	// ServerIP is the address of the syslog server.
	ServerIP string
	// Port is the port number the syslog server listens on.
	Port int
}

// MarshalJSON marshals a SyslogServer, writing unset members as null so
// unconfigured slots are sent back in the form the service reports them.
func (s SyslogServer) MarshalJSON() ([]byte, error) {
	var t struct {
		ServerIP *string
		Port     *int
	}

	if s.ServerIP != "" {
		t.ServerIP = &s.ServerIP
	}
	if s.Port != 0 {
		t.Port = &s.Port
	}

	return json.Marshal(t)
}

// Syslog is an instance of a Syslog object.
type Syslog struct {
	schemas.Entity

	Enabled bool `json:"EnableSyslog"`
	// Server is the address of the syslog server. When the service reports
	// more than one server this is the address of the first one, and Servers
	// holds all of them.
	Server string `json:"SyslogServer"`
	// Port is the port number of the syslog server given by Server.
	Port int `json:"SyslogPortNumber"`
	// Servers holds every syslog destination reported by services that return
	// SyslogServer as an array. It is empty for services that report a single
	// server in Server and Port.
	Servers []SyslogServer `json:"-"`

	// serversAreArray records that the service reported SyslogServer as an
	// array so that updates are sent back in the same form.
	serversAreArray bool

	// RawData holds the original serialized JSON so we can compare updates.
	RawData []byte
}

// UnmarshalJSON unmarshals a Syslog object from the raw JSON.
func (i *Syslog) UnmarshalJSON(b []byte) error {
	type temp Syslog
	var t struct {
		temp
		// SyslogServer is either a server address or, since BMC firmware
		// versions Gen 13 1.10 and Gen 14 1.08, an array of server objects, so
		// it needs to be inspected before it can be decoded.
		SyslogServer json.RawMessage
	}

	err := json.Unmarshal(b, &t)
	if err != nil {
		return err
	}

	*i = Syslog(t.temp)

	server := bytes.TrimSpace(t.SyslogServer)
	switch {
	case len(server) == 0 || bytes.Equal(server, []byte("null")):
		// No syslog server is configured.
	case server[0] == '[':
		if err := json.Unmarshal(server, &i.Servers); err != nil {
			return err
		}
		i.serversAreArray = true
		if len(i.Servers) > 0 {
			i.Server = i.Servers[0].ServerIP
			i.Port = i.Servers[0].Port
		}
	default:
		if err := json.Unmarshal(server, &i.Server); err != nil {
			return err
		}
	}

	// This is a read/write object, so we need to save the raw object data for later
	i.RawData = b

	return nil
}

// Update commits updates to this object's properties to the running system.
func (i *Syslog) Update() error {
	// Get a representation of the object's original state so we can find what
	// to update.
	orig := new(Syslog)
	err := orig.UnmarshalJSON(i.RawData)
	if err != nil {
		return err
	}

	// The payload is built here rather than by diffing the struct fields since
	// the servers are sent in whichever form the service reported them in.
	payload := map[string]any{}

	if i.Enabled != orig.Enabled {
		payload["EnableSyslog"] = i.Enabled
	}

	if i.serversAreArray {
		servers := i.updatedServers(orig)
		if !slices.Equal(servers, orig.Servers) {
			payload["SyslogServer"] = servers
		}
	} else {
		if i.Server != orig.Server {
			payload["SyslogServer"] = i.Server
		}
		if i.Port != orig.Port {
			payload["SyslogPortNumber"] = i.Port
		}
	}

	if len(payload) == 0 {
		return nil
	}

	return i.Patch(i.ODataID, payload)
}

// updatedServers returns the server list to send to a service that reports
// SyslogServer as an array. Changes to Server or Port are folded into the first
// entry so that the syslog server can be set the same way no matter which form
// the service reports.
func (i *Syslog) updatedServers(orig *Syslog) []SyslogServer {
	servers := slices.Clone(i.Servers)

	if i.Server == orig.Server && i.Port == orig.Port {
		return servers
	}

	if len(servers) == 0 {
		servers = make([]SyslogServer, 1)
	}
	servers[0] = SyslogServer{ServerIP: i.Server, Port: i.Port}

	return servers
}

// GetSyslog will get a Syslog instance from the service.
func GetSyslog(c schemas.Client, uri string) (*Syslog, error) {
	return schemas.GetObject[Syslog](c, uri)
}
