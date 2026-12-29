# The image of the comparison with tools in other languages.
#
# benchmark/compare-tools.sh builds it with the repository root as the context.
# Each download has a fixed version. A fixed checksum protects each file, and the
# archive signature protects each Debian package of the fixed snapshot.

# Debian 13 with Go 1.27.5, GCC 14.2, and Python 3.13.
FROM golang:1.27.5@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS tools

# EMBOSS 6.6.0 from the Debian archive of 2026-12-18.
RUN set -eu; \
	rm /etc/apt/sources.list.d/*; \
	key=/usr/share/keyrings/debian-archive-keyring.pgp; \
	snapshot=http://snapshot.debian.org/archive; \
	printf 'deb [check-valid-until=no signed-by=%s] %s %s main\n' \
		$key $snapshot/debian/20261218T000000Z trixie \
		$key $snapshot/debian/20261218T000000Z trixie-updates \
		$key $snapshot/debian-security/20261218T000000Z trixie-security \
		> /etc/apt/sources.list; \
	apt-get update; \
	apt-get install -y --no-install-recommends \
		emboss=6.6.0+dfsg-15+b1 emboss-lib=6.6.0+dfsg-15+b1 emboss-data=6.6.0+dfsg-15; \
	rm -r /var/lib/apt/lists/*

# esl-translate from the Easel library in HMMER 3.4, with the default compiler flags.
ADD --checksum=sha256:ca70d94fd0cf271bd7063423aabb116d42de533117343a9b27a65c17ff06fbf3 \
	http://eddylab.org/software/hmmer/hmmer-3.4.tar.gz /opt/download/
RUN set -eu; \
	mkdir /opt/hmmer; \
	tar -xzf /opt/download/hmmer-3.4.tar.gz -C /opt/hmmer --strip-components=1; \
	cd /opt/hmmer; \
	./configure > /opt/hmmer/configure.txt; \
	make -j 4 -C easel libeasel.a > /opt/hmmer/make.txt; \
	make -C easel/miniapps esl-translate >> /opt/hmmer/make.txt; \
	install easel/miniapps/esl-translate /usr/local/bin/

ADD --checksum=sha256:f0f68f3b595c9fa2ef7185a93a6f16a83d7411f9027318e8987031b8646d56bf \
	https://github.com/shenwei356/seqkit/releases/download/v2.14.0/seqkit_linux_arm64.tar.gz /opt/download/
RUN tar -xzf /opt/download/seqkit_linux_arm64.tar.gz -C /usr/local/bin seqkit

# Biopython and numpy. A wheel is a ZIP archive, so pip is not necessary.
# The compile step prevents a compilation of the modules in a timed run.
ADD --checksum=sha256:399914bf256ae0818756290568fafda95f9f14f55aa2be98fe571fb4f195144b \
	https://files.pythonhosted.org/packages/c9/e9/df02f16481760f1abd18ef210316d170e17f9519266fcc792b5605d7bc26/biopython-1.89-cp313-cp313-manylinux2014_aarch64.manylinux_2_17_aarch64.manylinux_2_28_aarch64.whl /opt/download/
ADD --checksum=sha256:ae2b8285d0b4eed24739c3ca9ec0fa424a0247489c01e1d5fe2815a599e11d33 \
	https://files.pythonhosted.org/packages/57/06/de83b859944409bb9058bc6110581a3d7fc1f54d6df1222744911d7f6b19/numpy-2.5.5-cp313-cp313-manylinux_2_27_aarch64.manylinux_2_28_aarch64.whl /opt/download/
RUN set -eu; \
	for wheel in /opt/download/*.whl; do python3 -I -m zipfile -e "$wheel" /opt/python; done; \
	python3 -I -m compileall -q /opt/python
ENV PYTHONPATH=/opt/python

# orfipy 0.0.4 with its dependencies. pyfastx has no wheel for Python 3.13, and
# its build needs the sources of three libraries beside setup.py.
FROM tools AS orfipy
RUN set -eu; \
	apt-get update; \
	apt-get install -y --no-install-recommends libpython3.13-dev; \
	rm -r /var/lib/apt/lists/*
ADD --checksum=sha256:b8736e1ab275a7a611d62a9718162988c6393e46f9a9074c690a75254fdcf760 \
	https://files.pythonhosted.org/packages/47/24/a5587e442b2cf07edd0ccaeb9c08b50c77a4b27c5e7d410ae1424ba620a9/orfipy-0.0.4.tar.gz /opt/download/
ADD --checksum=sha256:19d802cc13ee7774a3068bae3e4d4f419cc69aa237f2dd6366ce220a08b03dca \
	https://files.pythonhosted.org/packages/04/30/b637657b3b05c318307a74075e106eca49432f80237925c48367bcc2b471/pyfastx-2.3.1.tar.gz /opt/download/
ADD --checksum=sha256:aa73d8748095808471deaa8e6f34aa700e37f2f787f4425744f53fdd15a89c40 \
	https://www.sqlite.org/2024/sqlite-amalgamation-3470200.zip /opt/download/
ADD --checksum=sha256:72af66d44fcc14c22013b46b814d5d2514673dda3d115e64b690c1ad636e7b17 \
	https://github.com/madler/zlib/releases/download/v1.3.1/zlib131.zip /opt/download/
ADD --checksum=sha256:9bb275aaab2e827da49b3b2ba79709512d2fb912d9886e8af968f924d32ca9d4 \
	https://github.com/pauldmccarthy/indexed_gzip/archive/refs/tags/v1.10.3.zip /opt/download/
ADD --checksum=sha256:43e79e7f1737e8bd5290ee61bfbbc0af0a44975b8aa719ffbb00e3cd8c5c8e35 \
	https://files.pythonhosted.org/packages/5c/11/4464450c9c44719ab47082eda69424de22af51ef68c482f7e8c48a30a727/pyahocorasick-2.3.1-cp313-cp313-manylinux2014_aarch64.manylinux_2_17_aarch64.whl /opt/download/
ADD --checksum=sha256:b0726cecd84f9474419d67252add4ac0cd9811b04d61123054b9fb6f57df6e9e \
	https://files.pythonhosted.org/packages/63/65/37648c0c158dc222aba51c089eb3bdfa238e621674dc42d48706e639204f/psutil-7.2.2-cp36-abi3-manylinux2014_aarch64.manylinux_2_17_aarch64.manylinux_2_28_aarch64.whl /opt/download/
ADD --checksum=sha256:4f1d9991f5acc0ca119f9d443620b77f9d6b33703e51011c16baf57afb285fc6 \
	https://files.pythonhosted.org/packages/d1/d6/3965ed04c63042e047cb6a3e6ed1a63a35087b6a609aa3a15ed8ac56c221/colorama-0.4.6-py2.py3-none-any.whl /opt/download/
ADD --checksum=sha256:5aa4f21ac90350a2c3893e40049fd66daa37b636341f523e97bc554276954331 \
	https://files.pythonhosted.org/packages/06/e4/31d301aede84e5b3cb20d925274b68b5f07f5ca618f34464670b1289e6de/cython-3.3.2-cp313-cp313-manylinux2014_aarch64.manylinux_2_17_aarch64.manylinux_2_28_aarch64.whl /opt/download/
ADD --checksum=sha256:ca140b45d5325a9478f880e351484f62fef15f336462e449ca0c03c873d589c2 \
	https://files.pythonhosted.org/packages/ef/55/6dc6d6bb953bdfc52519a0059592c52b6e3b8ad51cf8256dffceb55b0610/setuptools-84.2.1-py3-none-any.whl /opt/download/
RUN set -eu; \
	cd /opt/download; \
	for wheel in cython*.whl setuptools*.whl; do python3 -I -m zipfile -e $wheel /opt/build; done; \
	for wheel in pyahocorasick*.whl psutil*.whl colorama*.whl; do python3 -I -m zipfile -e $wheel /opt/orfipy; done; \
	mkdir /opt/source; \
	tar -xzf pyfastx-2.3.1.tar.gz -C /opt/source; \
	tar -xzf orfipy-0.0.4.tar.gz -C /opt/source; \
	cp sqlite-amalgamation-3470200.zip /opt/source/pyfastx-2.3.1/; \
	cp zlib131.zip /opt/source/pyfastx-2.3.1/zlib-1.3.1.zip; \
	cp v1.10.3.zip /opt/source/pyfastx-2.3.1/indexed_gzip-1.10.3.zip
RUN --network=none set -eu; \
	export PYTHONPATH=/opt/build; \
	for name in pyfastx-2.3.1 orfipy-0.0.4; do \
		cd /opt/source/$name; \
		python3 setup.py build --build-lib /opt/orfipy; \
	done; \
	python3 -I -m compileall -q /opt/orfipy

# The Rust program for needletail and seq_io. Cargo.lock holds the checksum of each crate.
FROM rust:1.100.1-slim-trixie@sha256:ad7ede69a91f2774ba938f9beeb7971568f056854f269b7be7b27cfb4d72062e AS rust
WORKDIR /src
COPY benchmark/tools/fastaread-rust /src
RUN cargo build --release --locked && rustc --version > /src/rust-version.txt

FROM tools
COPY --from=orfipy /opt/orfipy /opt/orfipy
COPY --from=rust /src/target/release/fastaread-rust /usr/local/bin/
COPY --from=rust /src/rust-version.txt /opt/

# OrfM 2.1.1, the release binary.
ADD --checksum=sha256:24321b0effa01c085c023f36249fd15fc388fe7a6826bd5ca4eb4738a41750e5 \
	https://github.com/wwood/OrfM/releases/download/2.1.1/orfm-aarch64-unknown-linux-gnu.tar.xz /opt/download/
RUN set -eu; \
	python3 -I -m tarfile --filter data -e /opt/download/orfm-aarch64-unknown-linux-gnu.tar.xz /opt/orfm; \
	install /opt/orfm/orfm-aarch64-unknown-linux-gnu/orfm /usr/local/bin/

COPY benchmark/tools/measure.c /opt/programs/
RUN gcc -O2 -Wall -Wextra -Werror -o /usr/local/bin/measure /opt/programs/measure.c

# go.sum protects the two modules that the ribo command needs.
ARG GOPROXY=https://proxy.golang.org
COPY go.mod go.sum /src/
WORKDIR /src
RUN GOPROXY=$GOPROXY go mod download github.com/jessevdk/go-flags golang.org/x/sys

COPY cmd/ribo /src/cmd/ribo
COPY pkg /src/pkg
COPY benchmark/go.mod benchmark/go.sum /src/benchmark/
COPY benchmark/internal /src/benchmark/internal
COPY benchmark/cmd/fastaread /src/benchmark/cmd/fastaread
COPY benchmark/cmd/orfs /src/benchmark/cmd/orfs
COPY benchmark/cmd/revcomp /src/benchmark/cmd/revcomp
COPY benchmark/cmd/toolcompare /src/benchmark/cmd/toolcompare
RUN --network=none set -eu; \
	go build -trimpath -o /usr/local/bin/ ./cmd/ribo; \
	go -C benchmark build -trimpath -o /usr/local/bin/ ./cmd/fastaread ./cmd/orfs ./cmd/revcomp ./cmd/toolcompare; \
	rm -r /root/.cache/go-build

COPY benchmark/tools/biopython_fasta.py benchmark/tools/empty.py /opt/programs/
COPY --chmod=755 benchmark/tools/orfipy /usr/local/bin/
WORKDIR /work
