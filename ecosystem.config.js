module.exports = {
  apps: [
    {
      name: "jiosaavn-api",
      script: "./dist/index.js",
      interpreter: "/home/ubuntu/.nvm/versions/node/v24.18.0/bin/bun",
      env: {
        NODE_ENV: "production",
        PORT: 3010,
      },
    },
  ],
};
