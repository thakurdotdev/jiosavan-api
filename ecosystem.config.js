module.exports = {
  apps: [
    {
      name: "jiosaavn-api",
      script: "/home/ubuntu/.nvm/versions/node/v24.18.0/bin/bun",
      args: "run ./dist/index.js",
      interpreter: "none",
      env: {
        NODE_ENV: "production",
        PORT: 3010,
      },
    },
  ],
};
