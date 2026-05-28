export const manifest = (() => {
function __memo(fn) {
	let value;
	return () => value ??= (value = fn());
}

return {
	appDir: "_app",
	appPath: "_app",
	assets: new Set([]),
	mimeTypes: {},
	_: {
		client: {start:"_app/immutable/entry/start.CBoeyef_.js",app:"_app/immutable/entry/app.CmAAPAJY.js",imports:["_app/immutable/entry/start.CBoeyef_.js","_app/immutable/chunks/dmRMVXyG.js","_app/immutable/chunks/Btt9WBdb.js","_app/immutable/entry/app.CmAAPAJY.js","_app/immutable/chunks/Btt9WBdb.js","_app/immutable/chunks/B6FH1H8M.js","_app/immutable/chunks/v_jBEYI6.js"],stylesheets:[],fonts:[],uses_env_dynamic_public:false},
		nodes: [
			__memo(() => import('./nodes/0.js')),
			__memo(() => import('./nodes/1.js'))
		],
		remotes: {
			
		},
		routes: [
			
		],
		prerendered_routes: new Set(["/","/dashboard/audit","/dashboard/context","/dashboard/ingestion","/dashboard/social"]),
		matchers: async () => {
			
			return {  };
		},
		server_assets: {}
	}
}
})();
