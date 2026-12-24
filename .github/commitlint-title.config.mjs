import config from "../commitlint.config.mjs";

// Commitlint skips messages such as "Merge ..." or "Revert ..." by default; a squash merge would record them.
export default { ...config, defaultIgnores: false };
