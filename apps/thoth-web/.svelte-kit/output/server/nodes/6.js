

export const index = 6;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/dashboard/ingestion/_page.svelte.js')).default;
export const imports = ["_app/immutable/nodes/6.C2ViBfm4.js","_app/immutable/chunks/Btt9WBdb.js","_app/immutable/chunks/DYRYWNBZ.js","_app/immutable/chunks/v_jBEYI6.js"];
export const stylesheets = ["_app/immutable/assets/src.Cpqy4k2X.css","_app/immutable/assets/6.q9JDkrdg.css"];
export const fonts = [];
