import { cpSync, mkdirSync, rmSync, writeFileSync } from "node:fs";

rmSync("dist", { recursive: true, force: true });
mkdirSync("dist");
cpSync("out", "dist", { recursive: true });
writeFileSync("dist/.gitkeep", "");
