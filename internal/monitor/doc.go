// Package monitor measures the load of connected servers: CPU, memory, disks and uptime.
//
// Nothing runs on the server between two measurements, and there is no timer here: the page asks (Hub.Poll)
// as often as the user wants and stops asking when nobody can see the result. Each measurement is one short
// command in a channel of its own over the connection that is already open, so the terminal does not notice
// it. A server is never asked again before it has answered, and one that cannot be measured (not Linux, a
// restricted shell) is left alone until it is connected anew.
package monitor
