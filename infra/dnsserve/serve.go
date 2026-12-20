package dnsserve

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/kevintherm/devkit/infra/paths"
	"github.com/miekg/dns"
)

// Run serves UDP and TCP DNS on loopback until ctx ends.
func Run(ctx context.Context, layout paths.Layout, config string) error {
	cfg, err := load(ctx, layout, config)
	if err != nil {
		return err
	}
	files := []string{cfg.RecordsFile}
	if cfg.SystemHosts {
		if hosts, err := paths.ResolveSystemHosts(); err == nil {
			files = append(files, hosts)
		}
	}
	h := handler{table: newTable(cfg.Records, files), upstreams: cfg.Upstreams}
	addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(int(cfg.Port)))
	servers := []*dns.Server{
		{Addr: addr, Net: "udp", Handler: h},
		{Addr: addr, Net: "tcp", Handler: h, ReadTimeout: 5 * time.Second},
	}
	done := make(chan error, len(servers))
	for _, srv := range servers {
		go func() { done <- srv.ListenAndServe() }()
	}
	select {
	case err = <-done:
	case <-ctx.Done():
	}
	for _, srv := range servers {
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
		_ = srv.ShutdownContext(shutdown)
		cancel()
	}
	return err
}

type handler struct {
	table     *table
	upstreams []string
}

func (h handler) ServeDNS(w dns.ResponseWriter, req *dns.Msg) {
	if len(req.Question) != 1 {
		reply := new(dns.Msg)
		_ = w.WriteMsg(reply.SetRcode(req, dns.RcodeFormatError))
		return
	}
	q := req.Question[0]
	if ip, ok := h.table.lookup(q.Name); ok {
		_ = w.WriteMsg(local(req, q, ip))
		return
	}
	reply, err := h.forward(req)
	if err != nil {
		reply = new(dns.Msg)
		reply.SetRcode(req, dns.RcodeServerFailure)
	}
	_ = w.WriteMsg(reply)
}

// local answers with the record's family only. Asking for the other family
// gets NOERROR with no answers, so clients fall back instead of failing.
func local(req *dns.Msg, q dns.Question, ip net.IP) *dns.Msg {
	reply := new(dns.Msg)
	reply.SetReply(req)
	reply.Authoritative = true
	hdr := dns.RR_Header{Name: q.Name, Class: dns.ClassINET, Ttl: 60}
	if v4 := ip.To4(); v4 != nil && q.Qtype == dns.TypeA {
		hdr.Rrtype = dns.TypeA
		reply.Answer = append(reply.Answer, &dns.A{Hdr: hdr, A: v4})
	} else if v4 == nil && q.Qtype == dns.TypeAAAA {
		hdr.Rrtype = dns.TypeAAAA
		reply.Answer = append(reply.Answer, &dns.AAAA{Hdr: hdr, AAAA: ip})
	}
	return reply
}

func (h handler) forward(req *dns.Msg) (*dns.Msg, error) {
	var failed error
	for _, upstream := range h.upstreams {
		client := &dns.Client{Net: "udp", Timeout: 2 * time.Second}
		reply, _, err := client.Exchange(req, upstream)
		if err == nil && reply.Truncated {
			client.Net = "tcp"
			reply, _, err = client.Exchange(req, upstream)
		}
		if err == nil {
			return reply, nil
		}
		failed = errors.Join(failed, fmt.Errorf("%s: %w", upstream, err))
	}
	return nil, failed
}
