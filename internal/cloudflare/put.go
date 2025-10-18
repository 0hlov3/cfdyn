package cloudflare

import (
	"context"
	"fmt"
	"time"

	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/dns"
	"github.com/cloudflare/cloudflare-go/v6/option"
)

func PutIPv4() {
	client := cloudflare.NewClient(
		option.WithAPIToken("023e105f4ecef8ad9ca31a8372d0c353"),
	)

	recordResponse, err := client.DNS.Records.Update(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordUpdateParams{
			ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Body: dns.ARecordParam{
				Name:    cloudflare.F("example.com"),
				TTL:     cloudflare.F(dns.TTL1),
				Type:    cloudflare.F(dns.ARecordTypeA),
				Comment: cloudflare.String(fmt.Sprintf("cfdyn updated record at %s", time.Now())),
				Content: cloudflare.F("127.0.0.1"),
				Proxied: cloudflare.Bool(true),
			},
		},
	)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("%+v\n", recordResponse)
}

func PutIPv6() {
	client := cloudflare.NewClient(
		option.WithAPIToken("023e105f4ecef8ad9ca31a8372d0c353"),
	)

	recordResponse, err := client.DNS.Records.Update(
		context.TODO(),
		"023e105f4ecef8ad9ca31a8372d0c353",
		dns.RecordUpdateParams{
			ZoneID: cloudflare.F("023e105f4ecef8ad9ca31a8372d0c353"),
			Body: dns.AAAARecordParam{
				Name:    cloudflare.F("example.com"),
				TTL:     cloudflare.F(dns.TTL1),
				Type:    cloudflare.F(dns.AAAARecordTypeAAAA),
				Comment: cloudflare.String(fmt.Sprintf("cfdyn updated record at %s", time.Now())),
				Content: cloudflare.F("127.0.0.1"),
				Proxied: cloudflare.Bool(true),
			},
		},
	)
	if err != nil {
		panic(err.Error())
	}
	fmt.Printf("%+v\n", recordResponse)
}
