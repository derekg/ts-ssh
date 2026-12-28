ARG DEBIAN=trixie
FROM debian:${DEBIAN}-slim
RUN apt-get update && apt-get install -y --no-install-recommends openssh-server \
    && rm -rf /var/lib/apt/lists/* /etc/ssh/ssh_host_* \
    && useradd -u 1000 -d /tmp/home -s /bin/sh -p x tester
USER tester
WORKDIR /tmp
ENTRYPOINT ["/bin/sh", "/suite/fixture.sh"]
