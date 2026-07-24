module.exports = {
  apps: [
    {
      name: "jiosaavn-api",
      script: "./dist/index.js",
      interpreter: "bun",
      env: {
        NODE_ENV: "production",
        PORT: 3010,
      },
    },
  ],
};
