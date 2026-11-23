# Post-port edits of the Gloss crypto/x509: the platform verifier of macOS
# and Windows, through gloss/sys/crypto/x509.
import pathlib, sys

d = pathlib.Path(sys.argv[1])
(d / "root_platform.gl").write_text('''// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build darwin || windows

package x509

import (
	"errors"
	cryptox509sys "gloss/sys/crypto/x509"
)

// On macOS and Windows the certificates come from the platform's store,
// which its verifier uses directly.
var certFiles, certDirectories []string

// systemVerify verifies c with the platform's verifier (Security.framework
// on macOS, CryptoAPI on Windows).
fn (c Ref[Certificate]) systemVerify(opts Ref[VerifyOptions]) (chains [][]Ref[Certificate], err error) {
	var inters [][]byte
	if opts.Intermediates != nil {
		for _, lc := range opts.Intermediates.lazyCerts {
			ic, err := lc.getCert()
			if err != nil {
				return nil, err
			}
			inters = append(inters, ic.Raw)
		}
	}
	var usages []int
	for _, u := range opts.KeyUsages {
		usages = append(usages, int(u))
	}
	ders, kind, msg := cryptox509sys.x509PlatformVerify(c.Raw, inters, opts.DNSName, opts.CurrentTime, usages)
	switch kind {
	case 0:
	case 1:
		return nil, UnknownAuthorityError(Cert: c)
	case 2:
		return nil, HostnameError(Certificate: c, Host: opts.DNSName)
	case 3:
		return nil, CertificateInvalidError(Cert: c, Reason: Expired, Detail: msg)
	case 4:
		return nil, CertificateInvalidError(Cert: c, Reason: IncompatibleUsage, Detail: msg)
	default:
		return nil, errors.new(msg)
	}
	for _, chainDER := range ders {
		var chain []Ref[Certificate]
		for i, der := range chainDER {
			if i == 0 {
				chain = append(chain, c)
				continue
			}
			cc, err := parseCertificate(der)
			if err != nil {
				return nil, err
			}
			chain = append(chain, cc)
		}
		chains = append(chains, chain)
	}
	return chains, nil
}
''')
