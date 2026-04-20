FROM node:20-alpine

WORKDIR /app
COPY package.json package.json
RUN npm install --omit=dev

CMD ["node", "-e", "console.log('sbom demo container')"]
