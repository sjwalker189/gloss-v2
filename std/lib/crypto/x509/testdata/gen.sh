#!/bin/sh
# Copyright 2026 The Gloss Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# gen.sh makes the certificates and keys the x509 tests use, with the
# openssl command (3.4 or later), in this directory. They're valid from
# 2025 to 2045, except expired.pem; the tests verify at 2027-01-01.
set -e
cd "$(dirname "$0")"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
nb=20250101000000Z
na=20450101000000Z

key() { # key FILE ALGORITHM [OPTION]
	if [ -n "$3" ]; then
		openssl genpkey -algorithm "$2" -pkeyopt "$3" -out "$1"
	else
		openssl genpkey -algorithm "$2" -out "$1"
	fi
}

ext() { # ext NAME LINES...: an extensions file
	name=$1
	shift
	: > "$work/$name.ext"
	for l in "$@"; do
		echo "$l" >> "$work/$name.ext"
	done
}

# sign OUT KEY SUBJECT CA CAKEY EXTFILE [x509 options...]
sign() {
	out=$1 k=$2 subj=$3 ca=$4 cakey=$5 e=$6
	shift 6
	openssl req -new -key "$k" -subj "$subj" -out "$work/req.csr"
	openssl x509 -req -in "$work/req.csr" -CA "$ca" -CAkey "$cakey" -set_serial "0x$(openssl rand -hex 8)" \
		-not_before $nb -not_after $na -extfile "$work/$e.ext" -out "$out" "$@"
}

ext ca "basicConstraints=critical,CA:TRUE" "keyUsage=critical,keyCertSign,cRLSign" "subjectKeyIdentifier=hash"
ext ca0 "basicConstraints=critical,CA:TRUE,pathlen:0" "keyUsage=critical,keyCertSign,cRLSign" \
	"subjectKeyIdentifier=hash" "authorityKeyIdentifier=keyid"
ext ica "basicConstraints=critical,CA:TRUE" "keyUsage=critical,keyCertSign,cRLSign" \
	"subjectKeyIdentifier=hash" "authorityKeyIdentifier=keyid"
ext notca "basicConstraints=critical,CA:FALSE" "keyUsage=critical,keyCertSign,digitalSignature"
ext leaf "basicConstraints=critical,CA:FALSE" "keyUsage=critical,digitalSignature" "extendedKeyUsage=serverAuth" \
	"subjectAltName=DNS:example.com,DNS:*.example.com,IP:192.0.2.1,IP:2001:db8::1" "authorityKeyIdentifier=keyid"
ext plain "subjectAltName=DNS:plain.example.com"
ext client "extendedKeyUsage=clientAuth" "subjectAltName=DNS:client.example.com"
ext critical "subjectAltName=DNS:critical.example.com" "1.2.3.4=critical,DER:0500"
ext nc "basicConstraints=critical,CA:TRUE" "keyUsage=critical,keyCertSign" \
	"nameConstraints=critical,permitted;DNS:allowed.test,excluded;DNS:bad.allowed.test,permitted;IP:10.0.0.0/255.0.0.0"
ext ncgood "subjectAltName=DNS:www.allowed.test,DNS:allowed.test,IP:10.1.2.3"
ext ncother "subjectAltName=DNS:www.other.test"
ext ncexcluded "subjectAltName=DNS:www.bad.allowed.test"
ext ncip "subjectAltName=DNS:ip.allowed.test,IP:192.168.0.1"

# The root: ECDSA P-256, self-signed.
key root.key EC ec_paramgen_curve:P-256
openssl req -new -x509 -key root.key -subj "/C=NZ/O=Gloss/CN=Gloss Test Root" -not_before $nb -not_after $na \
	-addext "basicConstraints=critical,CA:TRUE" \
	-addext "keyUsage=critical,keyCertSign,cRLSign" -addext "subjectKeyIdentifier=hash" -out root.pem

# An intermediate: RSA 2048, with a path length of 0.
key inter.key RSA rsa_keygen_bits:2048
sign inter.pem inter.key "/O=Gloss/CN=Gloss Test Intermediate" root.pem root.key ca0 -sha256

# Leaves under it: ECDSA P-384 (PKCS #1 v1.5 with SHA-256), Ed25519 (PSS
# with SHA-256), RSA (SHA-512), and a SHA-1 one.
key leaf.key EC ec_paramgen_curve:P-384
sign leaf.pem leaf.key "/O=Gloss/CN=example.com" inter.pem inter.key leaf -sha256
key leaf-ed.key ED25519
sign leaf-pss.pem leaf-ed.key "/CN=pss.example.com" inter.pem inter.key plain -sha256 \
	-sigopt rsa_padding_mode:pss -sigopt rsa_pss_saltlen:digest
key leaf-rsa.key RSA rsa_keygen_bits:2048
sign leaf-sha512.pem leaf-rsa.key "/CN=plain.example.com" inter.pem inter.key plain -sha512
sign leaf-sha1.pem leaf-rsa.key "/CN=plain.example.com" inter.pem inter.key plain -sha1
sign client.pem leaf-rsa.key "/CN=client.example.com" inter.pem inter.key client -sha256
sign critical.pem leaf-rsa.key "/CN=critical.example.com" inter.pem inter.key critical -sha256
openssl req -new -key leaf-rsa.key -subj "/CN=plain.example.com" -out "$work/req.csr"
openssl x509 -req -in "$work/req.csr" -CA inter.pem -CAkey inter.key -set_serial 7 \
	-not_before 20180101000000Z -not_after 20200101000000Z -extfile "$work/plain.ext" -out expired.pem -sha256

# Under the intermediate, a CA it may not have (path length 0).
key inter2.key EC ec_paramgen_curve:P-256
sign inter2.pem inter2.key "/CN=Gloss Too Deep" inter.pem inter.key ica -sha256
sign deep.pem leaf-rsa.key "/CN=plain.example.com" inter2.pem inter2.key plain -sha256

# A certificate that isn't a CA's, signing one.
key notca.key EC ec_paramgen_curve:P-256
sign notca.pem notca.key "/CN=Not A CA" root.pem root.key notca -sha256
sign under-notca.pem leaf-rsa.key "/CN=plain.example.com" notca.pem notca.key plain -sha256

# A name-constrained intermediate (ECDSA P-384, signed with SHA-384) and
# leaves inside and outside its constraints.
key nc.key EC ec_paramgen_curve:P-384
sign nc.pem nc.key "/CN=Gloss Constrained" root.pem root.key nc -sha384
for n in ncgood ncother ncexcluded ncip; do
	sign $n.pem leaf-rsa.key "/CN=$n" nc.pem nc.key $n -sha384
done

# An Ed25519 root and a leaf under it.
key root-ed.key ED25519
openssl req -new -x509 -key root-ed.key -subj "/CN=Gloss Ed25519 Root" -not_before $nb -not_after $na \
	-addext "basicConstraints=critical,CA:TRUE" \
	-addext "keyUsage=critical,keyCertSign" -out root-ed.pem
sign leaf-under-ed.pem leaf-rsa.key "/CN=plain.example.com" root-ed.pem root-ed.key plain

# Keys in each encoding: PKCS #8 (all three), PKCS #1 RSA and SEC 1 EC.
openssl pkey -in leaf-rsa.key -out key-rsa-pkcs8.pem
openssl rsa -in leaf-rsa.key -traditional -out key-rsa-pkcs1.pem
openssl pkey -in leaf.key -out key-ec-pkcs8.pem
openssl ec -in leaf.key -out key-ec-sec1.pem
openssl pkey -in root.key -out key-p256-pkcs8.pem
openssl ec -in root.key -out key-p256-sec1.pem
openssl pkey -in leaf-ed.key -out key-ed25519-pkcs8.pem
rm -f ./*.key
