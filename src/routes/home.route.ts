import { Hono } from "hono";


export const home = new Hono().get("/", (c) =>
	c.json({
		status: "Success",
		message: "Welcome to Jiosavan API"
	})
);
