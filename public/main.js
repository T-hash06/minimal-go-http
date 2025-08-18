(function () {
    let contacts = [
        { id: cryptoRandomId(), name: 'Ada Lovelace', phone: '+44 1234 567890', email: 'ada@analytical.engine', tag: 'Historia' },
        { id: cryptoRandomId(), name: 'Alan Turing', phone: '+44 020 1234 5678', email: 'alan@bletchley.gov', tag: 'Trabajo' },
    ];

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

    render();

    els.form.addEventListener('submit', (e) => {
        e.preventDefault();
        const data = getFormData();
        if (!data.name.trim()) return;
        contacts.unshift({ id: cryptoRandomId(), ...data });
        els.form.reset();
        render();
    });

    els.search.addEventListener('input', () => render());

    els.tbody.addEventListener('click', (e) => {
        const btn = e.target.closest('button[data-action]');
        if (!btn) return;
        const id = btn.getAttribute('data-id');
        const action = btn.getAttribute('data-action');
        if (action === 'delete') {
            contacts = contacts.filter((c) => c.id !== id);
            render();
        } else if (action === 'edit') {
            const c = contacts.find((x) => x.id === id);
            if (!c) return;
            els.name.value = c.name || '';
            els.phone.value = c.phone || '';
            els.email.value = c.email || '';
            els.tag.value = c.tag || '';
            contacts = contacts.filter((x) => x.id !== id);
            render();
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
				<button class="btn" data-action="edit" data-id="${c.id}">Editar</button>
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
