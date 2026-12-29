FROM golang:1.26

# Ignore PHP Composer's root vendor/ directory when ./:/app is bind-mounted.
ENV GOFLAGS="-mod=readonly"

RUN mkdir /app

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY go.mk ./
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg

RUN chmod 777 -R /app

RUN make -f go.mk go-build
RUN make -f go.mk go-stats-build
RUN make -f go.mk go-http-build
RUN make -f go.mk go-console-build
RUN make -f go.mk go-cron-build
RUN make -f go.mk go-worker-build

# Container user & group
ARG USER_ID
ARG GROUP_ID

# Check if user and group doesn't exist before creating
RUN getent group "$GROUP_ID" || addgroup --gid "$GROUP_ID" user
RUN getent passwd "$USER_ID" || adduser --disabled-password --gecos '' --uid "$USER_ID" --gid "$GROUP_ID" user

USER "$USER_ID"

CMD ["/app/bin/receiver"]
