FROM node:20-alpine AS builder

WORKDIR /app

COPY package.json bun.lockb* ./
COPY libs/ui/package.json libs/ui/
COPY apps/thoth-web/package.json apps/thoth-web/

RUN npm install -g bun && bun install

COPY libs/ libs/
COPY apps/thoth-web/ apps/thoth-web/
COPY tsconfig.base.json .

RUN bun run --filter thoth-web build

FROM nginx:alpine

COPY --from=builder /app/apps/thoth-web/build /usr/share/nginx/html

COPY apps/thoth-web/nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
