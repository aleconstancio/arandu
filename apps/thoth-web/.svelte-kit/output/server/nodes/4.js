

export const index = 4;
let component_cache;
export const component = async () => component_cache ??= (await import('../entries/pages/dashboard/audit/_page.svelte.js')).default;
export const imports = ["_app/immutable/nodes/4.Ckc5zQqi.js","_app/immutable/chunks/Btt9WBdb.js","_app/immutable/chunks/DYRYWNBZ.js","_app/immutable/chunks/v_jBEYI6.js"];
export const stylesheets = ["_app/immutable/assets/src.Cpqy4k2X.css","_app/immutable/assets/4.CtU0Hsg3.css"];
export const fonts = [];
