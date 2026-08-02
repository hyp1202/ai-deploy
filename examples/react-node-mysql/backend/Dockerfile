FROM node:20-alpine
WORKDIR /app
COPY package*.json ./
RUN npm ci --omit=dev --ignore-scripts --no-audit --no-fund
COPY app.js ./
USER node
EXPOSE 8080
CMD ["node", "app.js"]
