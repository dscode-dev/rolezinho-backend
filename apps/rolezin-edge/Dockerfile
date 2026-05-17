# ---- base ----
FROM node:20-alpine AS base
WORKDIR /app
RUN apk add --no-cache openssl libc6-compat

# ---- deps ----
FROM base AS deps
COPY package*.json ./
COPY prisma ./prisma
RUN npm ci

# ---- dev (compose target) ----
FROM base AS dev
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN npx prisma generate || true
EXPOSE 3000
CMD ["npm", "run", "start:dev"]

# ---- build ----
FROM base AS build
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN npx prisma generate
RUN npm run build

# ---- runtime (prod) ----
FROM node:20-alpine AS runtime
WORKDIR /app
ENV NODE_ENV=production
RUN apk add --no-cache openssl libc6-compat
COPY --from=deps   /app/node_modules ./node_modules
COPY --from=build  /app/dist ./dist
COPY --from=build  /app/prisma ./prisma
COPY package*.json ./
USER node
EXPOSE 3000
CMD ["node", "dist/main.js"]
