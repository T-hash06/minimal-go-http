(function () {
    // contacts are loaded from the server
    let contacts = [];

    // small helper to call our API
    async function api(path, opts) {
        const res = await fetch(path, opts);
        const text = await res.text();
        let json = null;
        try { json = JSON.parse(text); } catch (e) { json = null; }
        return { res, text, json };
    }

    const els = {
        form: document.getElementById('contact-form'),
        name: document.getElementById('name'),
        phone: document.getElementById('phone'),
        email: document.getElementById('email'),
        tag: document.getElementById('tag'),
        tbody: document.getElementById('contacts-body'),
        empty: document.getElementById('empty-state'),
        search: document.getElementById('search'),
    };

    // load contacts from server and then render
    loadContacts();

    async function loadContacts() {
        try {
            const { res, json } = await api('/api/contacts');
            if (res.ok && Array.isArray(json)) {
                contacts = json.map((o) => ({
                    id: o.Id || o.id || cryptoRandomId(),
                    name: o.Name || o.name || '',
                    phone: o.Phone || o.phone || '',
                    email: o.Email || o.email || '',
                    tag: o.Tag || '',
                }));
            } else {
                contacts = [];
            }
        } catch (e) {
            contacts = [];
        }
        render();
    }

    els.form.addEventListener('submit', async (e) => {
        e.preventDefault();
        const data = getFormData();
        if (!data.name.trim()) return;

        // send to server
        const payload = { name: data.name, phone: data.phone, email: data.email, tag: data.tag };
        const { res, json } = await api('/api/contacts', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload) });
        if (res.ok) {
            // push to local list and re-render
            contacts.unshift({ id: json.Id || json.id || cryptoRandomId(), name: json.Name || json.name, phone: json.Phone || json.phone, email: json.Email || json.email, tag: json.Label || json.label || json.tag || '' });
            els.form.reset();
            render();
        } else {
            // fallback: add locally
            contacts.unshift({ id: cryptoRandomId(), ...data });
            els.form.reset();
            render();
        }
    });

    els.search.addEventListener('input', () => render());

    els.tbody.addEventListener('click', async (e) => {
        const btn = e.target.closest('button[data-action]');
        if (!btn) return;
        const id = btn.getAttribute('data-id');
        const action = btn.getAttribute('data-action');
        if (action === 'delete') {
            // call server to delete
            const { res } = await api(`/api/contacts?id=${encodeURIComponent(id)}`, { method: 'DELETE' });
            if (res.ok || res.status === 204) {
                contacts = contacts.filter((c) => c.id !== id);
                render();
            }
        }
    });

    function getFormData() {
        return {
            name: els.name.value.trim(),
            phone: els.phone.value.trim(),
            email: els.email.value.trim(),
            tag: els.tag.value.trim(),
        };
    }

    function render() {
        const q = (els.search.value || '').toLowerCase().trim();
        const filtered = !q
            ? contacts
            : contacts.filter((c) => [c.name, c.phone, c.email, c.tag].some((v) => (v || '').toLowerCase().includes(q)));

        els.tbody.innerHTML = '';
        if (filtered.length === 0) {
            els.empty.hidden = false;
            return;
        }
        els.empty.hidden = true;
        for (const c of filtered) {
            els.tbody.appendChild(row(c));
        }
    }

    function row(c) {
        const tr = document.createElement('tr');
        tr.innerHTML = `
			<td>${escapeHtml(c.name || '')}</td>
			<td>${escapeHtml(c.phone || '')}</td>
			<td>${escapeHtml(c.email || '')}</td>
			<td>${c.tag ? `<span class="chip">${escapeHtml(c.tag)}</span>` : ''}</td>
            <td class="actions col-actions">
                <button class="btn" data-action="delete" data-id="${c.id}">Eliminar</button>
            </td>
		`;
        return tr;
    }

    function escapeHtml(str) {
        return String(str)
            .replaceAll('&', '&amp;')
            .replaceAll('<', '&lt;')
            .replaceAll('>', '&gt;')
            .replaceAll('"', '&quot;')
            .replaceAll("'", '&#39;');
    }

    function cryptoRandomId() {
        if (window.crypto && crypto.randomUUID) return crypto.randomUUID();
        return 'id-' + Math.random().toString(16).slice(2) + Date.now().toString(16);
    }
})();
