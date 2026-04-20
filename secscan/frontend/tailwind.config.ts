import type { Config } from "tailwindcss";

const config: Config = {
  content: [
    "./app/**/*.{ts,tsx}",
    "./components/**/*.{ts,tsx}",
    "./lib/**/*.{ts,tsx}"
  ],
  theme: {
    extend: {
      colors: {
        ink: "#0a1722",
        mist: "#f4efe6",
        ember: "#c85b36",
        pine: "#1b5d54",
        gold: "#d7a63c",
        cloud: "#d7e5ef"
      },
      boxShadow: {
        panel: "0 24px 80px rgba(8, 20, 29, 0.12)"
      },
      backgroundImage: {
        "hero-glow":
          "radial-gradient(circle at 20% 20%, rgba(215,166,60,0.28), transparent 30%), radial-gradient(circle at 80% 0%, rgba(27,93,84,0.25), transparent 32%), linear-gradient(140deg, #f6f0e7 0%, #eef5fa 50%, #f5ede3 100%)"
      }
    }
  },
  plugins: []
};

export default config;
