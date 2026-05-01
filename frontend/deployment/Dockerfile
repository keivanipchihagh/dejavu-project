# Vite production build
FROM node:24-alpine AS build
WORKDIR /app

COPY package.json package-lock.json ./
RUN npm ci --legacy-peer-deps

COPY . .
ARG VITE_API_BASE=/api/v1
ENV VITE_API_BASE=$VITE_API_BASE
RUN npm run build

# Serve static dist + proxy /api
FROM node:24-alpine AS production
WORKDIR /app
ENV NODE_ENV=production

RUN printf '%s\n' '{"type":"module","private":true}' > package.json \
  && npm install express@^5.1.0 http-proxy-middleware@^3.0.5 \
     --omit=dev --no-audit --no-fund \
  && npm cache clean --force

COPY server.js ./
COPY --from=build /app/dist ./dist

EXPOSE 80
CMD ["node", "server.js"]
