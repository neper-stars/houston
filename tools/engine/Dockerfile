# Runs the original game (stars.exe) under Wine to check the files we write.
FROM debian:bookworm-slim
RUN dpkg --add-architecture i386 \
 && apt-get update \
 && apt-get install -y --no-install-recommends wine wine32 xvfb xauth procps \
 && rm -rf /var/lib/apt/lists/*
ENV WINEARCH=win32 WINEPREFIX=/wp WINEDEBUG=-all
RUN xvfb-run -a wineboot --init; wineserver -w; true
COPY generate.sh /generate.sh
ENTRYPOINT ["/bin/bash", "/generate.sh"]
