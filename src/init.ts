import path from "path";

// import config from "../config.json";
import defaultConfig from "../config.json";

export const initConfig = () => {
    console.log("Initializing default config...");

    Bun.write(path.join(process.cwd(), "config.json"), JSON.stringify(defaultConfig, null, 2));
    console.log(`Default config initialized successfully at ${path.join(process.cwd(), "config.json")}.`);

}
