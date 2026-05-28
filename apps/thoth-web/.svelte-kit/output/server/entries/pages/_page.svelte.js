import "../../chunks/dev.js";
import { n as Input, r as GlassCard } from "../../chunks/src.js";
//#region src/routes/+page.svelte
function _page($$renderer) {
	let email = "";
	let password = "";
	let error = "";
	let $$settled = true;
	let $$inner_renderer;
	function $$render_inner($$renderer) {
		$$renderer.push(`<div class="login-container svelte-1uha8ag"><div class="glow-orb animate-pulse-glow svelte-1uha8ag"></div> `);
		GlassCard($$renderer, {
			class: "login-card",
			children: ($$renderer) => {
				$$renderer.push(`<div class="header svelte-1uha8ag"><div class="logo svelte-1uha8ag">🧠</div> <h1 class="text-gradient-violet svelte-1uha8ag">TALOS AGENT</h1> <p class="subtitle svelte-1uha8ag">Cognitive Discord Gateway</p></div> <form class="login-form svelte-1uha8ag">`);
				Input($$renderer, {
					id: "email",
					type: "email",
					label: "E-mail Operacional",
					placeholder: "operator@talos.network",
					get value() {
						return email;
					},
					set value($$value) {
						email = $$value;
						$$settled = false;
					}
				});
				$$renderer.push(`<!----> `);
				Input($$renderer, {
					id: "password",
					type: "password",
					label: "Chave de Acesso",
					placeholder: "••••••••",
					error,
					get value() {
						return password;
					},
					set value($$value) {
						password = $$value;
						$$settled = false;
					}
				});
				$$renderer.push(`<!----> <button type="submit" class="submit-btn glass-interactive svelte-1uha8ag">Entrar no Sistema</button></form> <div class="footer mono svelte-1uha8ag"><span>SOVEREIGN RUNTIME ACTIVE</span></div>`);
			},
			$$slots: { default: true }
		});
		$$renderer.push(`<!----></div>`);
	}
	do {
		$$settled = true;
		$$inner_renderer = $$renderer.copy();
		$$render_inner($$inner_renderer);
	} while (!$$settled);
	$$renderer.subsume($$inner_renderer);
}
//#endregion
export { _page as default };
