FROM opentripplanner/opentripplanner:2.7.0

# Set working directory
WORKDIR /app

# Install dependencies
RUN apt-get update && \
    apt-get install -y dumb-init libzmq3-dev && \
    rm -rf /var/lib/apt/lists/*

# Copy the GoReleaser-built binary directly
COPY dist/otp-builder-agent_linux_amd64_v1/otp-builder-agent/otp-builder-agent /app/otp-builder-agent
RUN chmod +x /app/otp-builder-agent

# Copy other resources
COPY docker/otp-builder-agent/netex /app/netex
COPY docker/otp-builder-agent/res /app/res

# Set working directory
WORKDIR /app

# Entrypoint points to the binary
ENTRYPOINT ["/app/otp-builder-agent"]
