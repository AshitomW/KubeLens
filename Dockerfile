# ---- Backend builder ----
FROM golang:1.25-alpine AS backend-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/kubelens ./cmd/kubelens

# ---- Backend runtime ----
FROM gcr.io/distroless/static-debian12:nonroot AS backend
COPY --from=backend-builder /out/kubelens /usr/local/bin/kubelens
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/kubelens"]
CMD ["serve", "--addr", ":8080", "--db", "/data/kubelens.db"]

# ---- Web builder ----
FROM node:22-alpine AS web-builder
WORKDIR /app
COPY web/package.json web/package-lock.json web/.npmrc ./
RUN npm ci --ignore-scripts
COPY web ./
ENV NEXT_TELEMETRY_DISABLED=1
RUN npm run build

# ---- Web runtime ----
FROM node:22-alpine AS web
WORKDIR /app
ENV NODE_ENV=production
ENV NEXT_TELEMETRY_DISABLED=1
RUN addgroup -S kubelens && adduser -S kubelens -G kubelens
COPY --from=web-builder --chown=kubelens:kubelens /app/.next/standalone ./
COPY --from=web-builder --chown=kubelens:kubelens /app/.next/static ./.next/static
USER kubelens
EXPOSE 3000
CMD ["node", "server.js"]

