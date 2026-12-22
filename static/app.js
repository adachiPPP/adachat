(() => {
	'use strict';

	const root = document.getElementById('root');
	const toastBox = document.getElementById('toasts');

	const ICONS = {
		chat: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 11.5a8.4 8.4 0 0 1-8.5 8.4 8.8 8.8 0 0 1-3.8-.8L3 21l1.9-5.4a8.4 8.4 0 1 1 16.1-4.1z"/><path d="M8 10h.01M12 10h.01M16 10h.01"/></svg>',
		plus: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>',
		send: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m22 2-7 20-4-9-9-4Z"/><path d="M22 2 11 13"/></svg>',
		logout: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 21H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h4"/><path d="m16 17 5-5-5-5"/><path d="M21 12H9"/></svg>',
		users: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>',
		search: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="8"/><path d="m21 21-4.3-4.3"/></svg>',
		copy: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg>',
		menu: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 7h16M4 12h16M4 17h16"/></svg>',
		check: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m20 6-11 11-5-5"/></svg>',
		x: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round"><path d="M18 6 6 18M6 6l12 12"/></svg>',
		settings: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.88l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06A1.7 1.7 0 0 0 15 19.4a1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09A1.7 1.7 0 0 0 9 19.4a1.7 1.7 0 0 0-1.88.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06A1.7 1.7 0 0 0 4.6 15a1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09A1.7 1.7 0 0 0 4.6 9a1.7 1.7 0 0 0-.34-1.88l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06A1.7 1.7 0 0 0 9 4.6h.09A1.7 1.7 0 0 0 10 3.05V3a2 2 0 1 1 4 0v.09A1.7 1.7 0 0 0 15 4.6a1.7 1.7 0 0 0 1.88-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06A1.7 1.7 0 0 0 19.4 9v.09A1.7 1.7 0 0 0 20.95 10H21a2 2 0 1 1 0 4h-.09A1.7 1.7 0 0 0 19.4 15z"/></svg>',
		edit: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 20h9"/><path d="M16.5 3.5a2.1 2.1 0 0 1 3 3L7 19l-4 1 1-4Z"/></svg>',
		trash: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3 6h18M8 6V4h8v2M19 6l-1 14H6L5 6M10 11v5M14 11v5"/></svg>',
		more: '<svg viewBox="0 0 24 24" fill="currentColor"><circle cx="5" cy="12" r="1.8"/><circle cx="12" cy="12" r="1.8"/><circle cx="19" cy="12" r="1.8"/></svg>',
		paperclip: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.4 11.6-8.9 8.9a6 6 0 0 1-8.5-8.5l9.2-9.2a4 4 0 1 1 5.7 5.7l-9.2 9.2a2 2 0 1 1-2.8-2.8l8.5-8.5"/></svg>',
		pin: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 17v5"/><path d="M5 17h14l-2-5V4H7v8l-2 5Z"/></svg>',
		reply: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M9 17H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v4"/><path d="m9 21-6-6 6-6"/><path d="M21 21v-2a4 4 0 0 0-4-4H3"/></svg>',
		smile: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M8 14s1.5 2 4 2 4-2 4-2"/><path d="M9 9h.01M15 9h.01"/></svg>',
		phone: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="7" y="2.5" width="10" height="19" rx="2"/><path d="M11 18.5h2"/></svg>',
		chevron: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="m6 9 6 6 6-6"/></svg>',
		mic: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="9" y="2" width="6" height="12" rx="3"/><path d="M5 10v2a7 7 0 0 0 14 0v-2"/><path d="M12 19v3M8 22h8"/></svg>',
		headphones: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 14v-2a8 8 0 0 1 16 0v2"/><rect x="2" y="14" width="5" height="7" rx="2"/><rect x="17" y="14" width="5" height="7" rx="2"/></svg>',
		gift: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="8" width="18" height="4" rx="1"/><path d="M12 8v13M5 12v9h14v-9"/><path d="M7.5 8a2.5 2.5 0 1 1 0-5C11 3 12 8 12 8s1-5 4.5-5a2.5 2.5 0 1 1 0 5"/></svg>',
		gif: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="5" width="20" height="14" rx="2.5"/><text x="12" y="15.5" text-anchor="middle" font-size="6" font-weight="700" fill="currentColor" stroke="none" font-family="Arial, sans-serif">GIF</text></svg>',
		sticker: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M14 3H6a3 3 0 0 0-3 3v12a3 3 0 0 0 3 3h8l7-7V6a3 3 0 0 0-3-3Z"/><path d="M14 21v-4a3 3 0 0 1 3-3h4"/><path d="M8 13s1.2 1.5 3 1.5S14 13 14 13"/><path d="M9 9h.01M13 9h.01"/></svg>',
		inbox: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M22 12h-6l-2 3h-4l-2-3H2"/><path d="m5 5-3 7v6a2 2 0 0 0 2 2h16a2 2 0 0 0 2-2v-6l-3-7Z"/></svg>',
		bell: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 8a6 6 0 0 1 12 0c0 7 3 7 3 9H3c0-2 3-2 3-9"/><path d="M10 21h4"/></svg>',
		threads: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 4h16v10H8l-4 4V4Z"/><path d="M8 8h8M8 11h5"/></svg>',
		video: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="2" y="6" width="14" height="12" rx="2"/><path d="m16 10 6-4v12l-6-4"/></svg>',
		compass: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="m16 8-2.5 5.5L8 16l2.5-5.5Z"/></svg>',
		nitro: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8Z"/><path d="m19 16 .7 2.3L22 19l-2.3.7L19 22l-.7-2.3L16 19l2.3-.7Z"/></svg>',
		shop: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M6 2 3 6v14a2 2 0 0 0 2 2h14a2 2 0 0 0 2-2V6l-3-4Z"/><path d="M3 6h18"/><path d="M16 10a4 4 0 0 1-8 0"/></svg>',
		calendar: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="17" rx="2"/><path d="M16 2v4M8 2v4M3 10h18"/></svg>',
		boost: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m13 2-9 12h7l-1 8 9-12h-7Z"/></svg>',
		help: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M9.2 9a2.9 2.9 0 1 1 3.8 2.8c-.7.3-1 1-1 1.7v.3"/><path d="M12 17h.01"/></svg>',
		speaker: '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11 5 6 9H3v6h3l5 4V5Z"/><path d="M15 9a4 4 0 0 1 0 6"/><path d="M18 6a8 8 0 0 1 0 12"/></svg>'
	};

	const STANDARD_EMOJIS = [
		'😀', '😂', '🥹', '😍', '😎', '🤔', '😭', '😡',
		'👍', '👎', '❤️', '💔', '🔥', '✨', '🎉', '🎊',
		'💀', '👀', '🐱', '🐶', '🌸', '🌈', '🌙', '☀️',
		'🍕', '🍰', '☕', '🎮', '💻', '🎧', '📌', '✅',
		'❌', '😺', '😸', '😹', '😻', '🙀', '😿', '💜'
	];

	const notificationSound = new Audio('/static/notification.wav');
	notificationSound.preload = 'auto';
	notificationSound.volume = 0.65;
	let notificationSoundReady = false;
	let lastNotificationAt = 0;

	function unlockNotificationSound() {
		if (notificationSoundReady) return;
		notificationSound.muted = true;
		notificationSound.play().then(() => {
			notificationSound.pause();
			notificationSound.currentTime = 0;
			notificationSound.muted = false;
			notificationSoundReady = true;
		}).catch(() => {
			notificationSound.muted = false;
		});
	}

	function playNotificationSound() {
		if (state.myStatus === 'dnd') return;
		const now = Date.now();
		if (now - lastNotificationAt < 800) return;
		lastNotificationAt = now;
		notificationSound.currentTime = 0;
		notificationSound.play().catch(() => {});
	}

	window.addEventListener('pointerdown', unlockNotificationSound);
	window.addEventListener('keydown', unlockNotificationSound);

	const state = {
		booted: false,
		me: null,
		servers: [],
		friends: [],
		requests: [],
		dms: [],
		presence: new Map(),
		mobile: new Set(),
		myStatus: 'online',
		myPlatformRole: 'user',
		openReports: 0,
		mySettings: { text_size: 14, theme_a: '#2563eb', theme_b: '#0b1220', nameplate: '', auto_purge: false },
		pendingFiles: [],
		replyTo: null,
		editingMessage: null,
		active: null,
		messages: [],
		messageIds: new Set(),
		messagesLoading: false,
		loadingOlder: false,
		forceScroll: false,
		draft: '',
		sending: false,
		friendsTab: 'online',
		friendQuery: '',
		friendSearch: '',
		directoryQuery: '',
		dmSearch: '',
		memberSearch: '',
		profileCache: new Map(),
		profileLoading: new Set(),
		profileVersions: new Map(),
		voiceRooms: new Map(),
		voice: {
			status: 'idle',
			channelId: null,
			callConvId: null,
			serverId: null,
			muted: false,
			deafened: false,
			localStream: null,
			peers: new Map(),
			analysers: new Map(),
			speaking: new Set(),
			audioCtx: null,
			meterTimer: null
		},
		dmCall: {
			conversationId: null,
			status: 'idle',
			user: null,
			startedAt: 0,
			timer: null,
			ringTimer: null,
			incomingModal: null
		},
		unread: new Map(),
		typing: new Map(),
		typingTimers: new Map(),
		lastTypingAt: 0,
		ws: null,
		wsDelay: 1000,
		wsTimer: null,
		joiningInvite: false
	};



	function h(tag, props, ...children) {
		const el = document.createElement(tag);
		if (props) {
			for (const [k, v] of Object.entries(props)) {
				if (v === null || v === undefined || v === false) continue;
				if (k === 'class') el.className = v;
				else if (k === 'dataset') Object.assign(el.dataset, v);
				else if (k.startsWith('on') && typeof v === 'function') el.addEventListener(k.slice(2).toLowerCase(), v);
				else if (k === 'html') el.innerHTML = v;
				else if (v === true) el.setAttribute(k, '');
				else el.setAttribute(k, v);
			}
		}
		for (const child of children.flat()) {
			if (child === null || child === undefined || child === false) continue;
			el.append(child instanceof Node ? child : document.createTextNode(String(child)));
		}
		return el;
	}

	function icon(name, cls) {
		const span = h('span', { class: cls || '' });
		span.innerHTML = ICONS[name] || '';
		return span;
	}

	function initials(name) {
		const parts = String(name || '?').trim().split(/\s+/).filter(Boolean);
		if (parts.length === 0) return '?';
		if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
		return (parts[0][0] + parts[1][0]).toUpperCase();
	}

	const AVATAR_COLORS = [
		['#1d4ed8', '#0b1220'],
		['#0369a1', '#08131f'],
		['#1e40af', '#0a1020'],
		['#334155', '#0b0f16'],
		['#0f766e', '#071412'],
		['#4c1d95', '#100a1e']
	];

	function colorFor(name) {
		let n = 0;
		for (const c of String(name || '?')) n = (n + c.charCodeAt(0)) % 997;
		const pair = AVATAR_COLORS[n % AVATAR_COLORS.length];
		return `linear-gradient(145deg, ${pair[0]}, ${pair[1]})`;
	}

	function displayName(user) {
		if (!user) return 'unknown';
		return user.display_name || user.username || 'unknown';
	}

	function statusFor(userID) {
		if (state.me && userID === state.me.id) return state.myStatus || 'online';
		return state.presence.get(userID) || 'offline';
	}

	function isOnline(userID) {
		const s = statusFor(userID);
		return s === 'online' || s === 'idle' || s === 'dnd';
	}

	function platformRank(role) {
		switch (role) {
			case 'owner': return 3;
			case 'admin': return 2;
			case 'mod': return 1;
			default: return 0;
		}
	}

	function canModeratePlatform() {
		return platformRank(state.myPlatformRole) >= 1;
	}

	function canAdminPlatform() {
		return platformRank(state.myPlatformRole) >= 2;
	}

	function isPlatformOwner() {
		return platformRank(state.myPlatformRole) >= 3;
	}

	function platformRoleLabel(role) {
		switch (role) {
			case 'owner': return 'Owner';
			case 'admin': return 'Admin';
			case 'mod': return 'Moderator';
			default: return '';
		}
	}

	function moderationActive(moderation) {
		if (!moderation) return false;
		return !!moderation.permanent || Number(moderation.until || 0) > Date.now() / 1000;
	}

	function restrictionLabel(moderation) {
		if (!moderation) return '';
		const kind = moderation.kind === 'ban' ? 'Banned' : 'Suspended';
		if (moderation.permanent) return kind + ' permanently';
		if (moderation.until) return kind + ' until ' + new Date(moderation.until * 1000).toLocaleString();
		return kind;
	}

	function statusLabel(status) {
		switch (status) {
			case 'online': return 'Online';
			case 'idle': return 'Idle';
			case 'dnd': return 'Do Not Disturb';
			default: return 'Offline';
		}
	}

	function statusDotClass(status) {
		return 'status-dot status-' + (status || 'offline');
	}

	function applyUserSettings() {
		const size = Number(state.mySettings.text_size) || 14;
		document.documentElement.style.setProperty('--chat-text-size', size + 'px');
	}

	function nameColor(user, roleColor) {
		if (roleColor) return roleColor;
		return (user && user.nameplate) || '';
	}

	function withMediaVersion(url, userID) {
		if (!url || !userID) return url;
		const version = state.profileVersions.get(userID);
		if (!version) return url;
		return url + (url.includes('?') ? '&' : '?') + 'v=' + version;
	}

	function avatar(user, size = 36, opts = {}) {
		const wrap = h('div', { class: 'avatar-wrap', style: `width:${size}px;height:${size}px` });
		if (user && user.avatar_url) {
			const img = h('img', { class: 'avatar', src: withMediaVersion(user.avatar_url, user.id), alt: '', loading: 'lazy' });
			img.addEventListener('error', () => {
				img.replaceWith(fallbackAvatar(user));
			}, { once: true });
			wrap.append(img);
		} else {
			wrap.append(fallbackAvatar(user));
		}
		if (opts.status !== false && user && user.id) {
			const dot = h('span', {
				class: statusDotClass(statusFor(user.id)),
				dataset: { userStatus: String(user.id) }
			});
			wrap.append(dot);
		}
		return wrap;
	}

	function fallbackAvatar(user) {
		return h('div', {
			class: 'avatar avatar-fallback',
			style: `background:${colorFor(user ? user.username : '?')}`
		}, initials(displayName(user)));
	}

	function formatTime(ts) {
		return new Date(ts * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	}

	function dayLabel(ts) {
		const d = new Date(ts * 1000);
		const now = new Date();
		const today = new Date(now.getFullYear(), now.getMonth(), now.getDate());
		const that = new Date(d.getFullYear(), d.getMonth(), d.getDate());
		const diff = Math.round((today - that) / 86400000);
		if (diff === 0) return 'Today';
		if (diff === 1) return 'Yesterday';
		return d.toLocaleDateString([], { month: 'short', day: 'numeric', year: 'numeric' });
	}

	function dayKey(ts) {
		const d = new Date(ts * 1000);
		return d.getFullYear() + '-' + d.getMonth() + '-' + d.getDate();
	}

	function toast(message, type) {
		const el = h('div', { class: 'toast ' + (type || 'error') }, String(message));
		toastBox.append(el);
		setTimeout(() => el.remove(), 3800);
	}

	function linkify(el, text) {
		const re = /(https?:\/\/[^\s<>]+)/g;
		let last = 0;
		let m;
		while ((m = re.exec(text)) !== null) {
			if (m.index > last) el.append(document.createTextNode(text.slice(last, m.index)));
			const a = h('a', { href: m[0], target: '_blank', rel: 'noopener noreferrer' }, m[0]);
			el.append(a);
			last = m.index + m[0].length;
		}
		if (last < text.length) el.append(document.createTextNode(text.slice(last)));
	}

	function previewText(text) {
		let s = String(text || '')
			.replace(/```[\s\S]*?```/g, '[code]')
			.replace(/`([^`]*)`/g, '$1')
			.replace(/\*\*|__|~~|\*|_/g, '')
			.replace(/\s+/g, ' ')
			.trim();
		if (!s) return 'Attachment';
		return s.length > 90 ? s.slice(0, 90) + '…' : s;
	}

	function mediaGroups(kind) {
		const groups = [];
		for (const server of state.servers) {
			const items = (kind === 'emoji' ? server.emojis : server.stickers) || [];
			if (items.length) groups.push({ server, items });
		}
		const active = activeServer();
		if (active) {
			groups.sort((a, b) => (a.server.id === active.id ? 0 : 1) - (b.server.id === active.id ? 0 : 1));
		}
		return groups;
	}

	function findCustomEmoji(name) {
		const needle = name.toLowerCase();
		for (const server of state.servers) {
			const found = (server.emojis || []).find(e => e.name.toLowerCase() === needle);
			if (found) return found;
		}
		return null;
	}

	function renderInline(parent, text) {
		let i = 0;
		while (i < text.length) {
			const rest = text.slice(i);
			let m;
			if ((m = rest.match(/^:([a-zA-Z0-9_]{2,32}):/))) {
				const emoji = findCustomEmoji(m[1]);
				if (emoji) {
					parent.append(h('img', {
						class: 'custom-emoji',
						src: emoji.url,
						alt: m[0],
						draggable: 'false'
					}));
					i += m[0].length;
					continue;
				}
			}
			if ((m = rest.match(/^`([^`\n]+)`/))) {
				parent.append(h('code', {}, m[1]));
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^\*\*([^*\n]+)\*\*/))) {
				const el = h('strong');
				renderInline(el, m[1]);
				parent.append(el);
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^__([^_\n]+)__/))) {
				const el = h('u');
				renderInline(el, m[1]);
				parent.append(el);
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^~~([^~\n]+)~~/))) {
				const el = h('s');
				renderInline(el, m[1]);
				parent.append(el);
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^\*([^*\n]+)\*/))) {
				const el = h('em');
				renderInline(el, m[1]);
				parent.append(el);
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^_([^_\n]+)_/))) {
				const el = h('em');
				renderInline(el, m[1]);
				parent.append(el);
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^\[([^\]]+)\]\((https?:\/\/[^\s)]+)\)/))) {
				parent.append(h('a', { href: m[2], target: '_blank', rel: 'noopener noreferrer' }, m[1]));
				i += m[0].length;
				continue;
			}
			if ((m = rest.match(/^https?:\/\/[^\s<>]+/))) {
				const url = m[0].replace(/[.,!?;:]+$/, '');
				parent.append(h('a', { href: url, target: '_blank', rel: 'noopener noreferrer' }, url));
				i += url.length;
				continue;
			}
			if ((m = rest.match(/^\|\|([^|\n]+)\|\|/))) {
				parent.append(h('span', { class: 'spoiler' }, m[1]));
				i += m[0].length;
				continue;
			}
			parent.append(document.createTextNode(text[i]));
			i++;
		}
	}

	function renderMarkdown(container, text) {
		const lines = String(text || '').split('\n');
		let i = 0;
		while (i < lines.length) {
			const line = lines[i];
			if (/^```/.test(line)) {
				const lang = line.slice(3).trim();
				i++;
				const code = [];
				while (i < lines.length && !/^```/.test(lines[i])) {
					code.push(lines[i]);
					i++;
				}
				if (i < lines.length) i++;
				const pre = h('pre');
				const codeEl = h('code');
				if (lang) codeEl.dataset.lang = lang;
				codeEl.textContent = code.join('\n');
				pre.append(codeEl);
				container.append(pre);
				continue;
			}
			if (/^-#\s+/.test(line)) {
				const sub = h('div', { class: 'md-subtext' });
				renderInline(sub, line.replace(/^-#\s+/, ''));
				container.append(sub);
				i++;
				continue;
			}
			if (/^>\s?/.test(line)) {
				const quote = h('blockquote');
				while (i < lines.length && /^>\s?/.test(lines[i])) {
					const p = h('div', { class: 'md-line' });
					renderInline(p, lines[i].replace(/^>\s?/, ''));
					quote.append(p);
					i++;
				}
				container.append(quote);
				continue;
			}
			if (/^[-*]\s+/.test(line)) {
				const ul = h('ul');
				while (i < lines.length && /^[-*]\s+/.test(lines[i])) {
					const li = h('li');
					renderInline(li, lines[i].replace(/^[-*]\s+/, ''));
					ul.append(li);
					i++;
				}
				container.append(ul);
				continue;
			}
			if (/^\d+\.\s+/.test(line)) {
				const ol = h('ol');
				while (i < lines.length && /^\d+\.\s+/.test(lines[i])) {
					const li = h('li');
					renderInline(li, lines[i].replace(/^\d+\.\s+/, ''));
					ol.append(li);
					i++;
				}
				container.append(ol);
				continue;
			}
			if (/^#{1,3}\s+/.test(line)) {
				const level = line.match(/^(#{1,3})/)[1].length;
				const heading = h('h' + (level + 2));
				renderInline(heading, line.replace(/^#{1,3}\s+/, ''));
				container.append(heading);
				i++;
				continue;
			}
			if (line === '') {
				const restEmpty = lines.slice(i).every(l => l === '');
				if (restEmpty || container.childElementCount === 0) {
					i++;
					continue;
				}
				if (!container.lastElementChild?.classList.contains('md-blank')) {
					container.append(h('div', { class: 'md-blank' }));
				}
				i++;
				continue;
			}
			const div = h('div', { class: 'md-line' });
			renderInline(div, line);
			container.append(div);
			i++;
		}
	}

	function copyText(text) {
		if (navigator.clipboard && window.isSecureContext) {
			navigator.clipboard.writeText(text).then(() => toast('Copied', 'ok')).catch(() => fallbackCopy(text));
		} else {
			fallbackCopy(text);
		}
	}

	function fallbackCopy(text) {
		const ta = h('textarea', { style: 'position:fixed;opacity:0;top:0;left:0' });
		ta.value = text;
		document.body.append(ta);
		ta.select();
		try {
			document.execCommand('copy');
			toast('Copied', 'ok');
		} catch {
			toast('Could not copy');
		}
		ta.remove();
	}

	async function api(path, opts = {}) {
		const headers = new Headers(opts.headers || {});
		let body = opts.body;
		if (opts.method && opts.method !== 'GET') {
			headers.set('X-Chat-CSRF', '1');
			if (body && typeof body !== 'string' && !(body instanceof FormData)) {
				headers.set('Content-Type', 'application/json');
				body = JSON.stringify(body);
			}
		}
		const res = await fetch(path, {
			method: opts.method || 'GET',
			headers,
			body,
			credentials: 'same-origin'
		});
		let data = null;
		const ct = res.headers.get('content-type') || '';
		if (ct.includes('application/json')) {
			data = await res.json().catch(() => null);
		}
		if (!res.ok) {
			if (res.status === 401) renderLogin();
			const err = new Error((data && data.error) || `request failed (${res.status})`);
			err.status = res.status;
			throw err;
		}
		return data;
	}



	function renderLogin() {
		state.booted = false;
		state.me = null;
		if (state.ws) {
			try { state.ws.close(); } catch {}
			state.ws = null;
		}
		root.replaceChildren();
		const head = h('div', { class: 'login-head' },
			h('div', { class: 'login-brand' },
				h('img', { class: 'login-mark', src: '/favicon.svg', alt: '' }),
				h('span', {}, 'adachat')
			)
		);
		const username = h('input', {
			class: 'login-input',
			type: 'text',
			placeholder: 'username',
			autocomplete: 'username',
			maxlength: '32',
			required: true
		});
		const password = h('input', {
			class: 'login-input',
			type: 'password',
			placeholder: 'password',
			autocomplete: 'current-password',
			minlength: '8',
			maxlength: '72',
			required: true
		});
		const confirm = h('input', {
			class: 'login-input hidden',
			type: 'password',
			placeholder: 'confirm password',
			autocomplete: 'new-password',
			minlength: '8',
			maxlength: '72'
		});
		const error = h('p', { class: 'login-error hidden' });
		let mode = 'login';
		const submit = h('button', { class: 'login-submit', type: 'submit' }, 'sign in');
		const switchMode = h('button', { class: 'login-switch', type: 'button' }, 'new here? create an account');
		const form = h('form', { class: 'login-form' },
			h('div', { class: 'login-divider' }, h('span', {}, 'or use a local account')),
			username,
			password,
			confirm,
			error,
			submit,
			switchMode
		);
		const setMode = next => {
			mode = next;
			const registering = mode === 'register';
			confirm.classList.toggle('hidden', !registering);
			confirm.required = registering;
			password.autocomplete = registering ? 'new-password' : 'current-password';
			submit.textContent = registering ? 'create account' : 'sign in';
			switchMode.textContent = registering ? 'already have an account? sign in' : 'new here? create an account';
			error.classList.add('hidden');
		};
		switchMode.addEventListener('click', () => setMode(mode === 'login' ? 'register' : 'login'));
		form.addEventListener('submit', async e => {
			e.preventDefault();
			error.classList.add('hidden');
			const u = username.value.trim();
			const p = password.value;
			if (mode === 'register' && p !== confirm.value) {
				error.textContent = 'passwords do not match, meow';
				error.classList.remove('hidden');
				return;
			}
			submit.disabled = true;
			try {
				const res = await fetch(mode === 'register' ? '/api/register' : '/api/login', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json', 'X-Chat-CSRF': '1' },
					credentials: 'same-origin',
					body: JSON.stringify({ username: u, password: p })
				});
				const data = await res.json().catch(() => ({}));
				if (!res.ok) {
					error.textContent = data.error || 'could not sign in';
					error.classList.remove('hidden');
					return;
				}
				window.location.href = '/';
			} catch {
				error.textContent = 'could not reach the server, meow';
				error.classList.remove('hidden');
			} finally {
				submit.disabled = false;
			}
		});
		const panel = h('div', { class: 'login-panel' },
			h('h1', { class: 'login-title' }, 'this is my chatting platform!'),
			h('p', { class: 'login-sub' }, 'you are welcomed here :3'),
			h('a', { class: 'login-action', href: '/auth/login' },
				h('span', {}, 'sign in with adachigit'),
				h('span', { class: 'login-arrow', 'aria-hidden': 'true' }, '→')
			),
			form,
			h('p', { class: 'login-note' }, 'local accounts stay on adachat and are not linked to adachigit.')
		);
		root.append(h('div', { class: 'login' }, head, h('div', { class: 'login-main' }, panel)));
	}



	async function boot() {
		try {
			const data = await api('/api/bootstrap');
			state.booted = true;
			applyBootstrap(data);
			connectWS();
			if (!location.hash) history.replaceState(null, '', '#/friends');
			handleRoute();
		} catch (err) {
			if (err.status === 401) {
				renderLogin();
			} else {
				renderLogin();
				toast(err.message || 'could not connect');
			}
		}
	}

	function applyBootstrap(data) {
		state.me = data.user;
		state.servers = data.servers || [];
		state.friends = data.friends || [];
		state.requests = data.requests || [];
		state.dms = data.dms || [];
		state.presence = new Map((data.presence || []).map(p => [p.user_id, p.status]));
		state.mobile = new Set((data.presence || []).filter(p => p.mobile).map(p => p.user_id));
		state.myStatus = data.my_status || 'online';
		state.myPlatformRole = data.my_platform_role || 'user';
		state.openReports = data.open_reports || 0;
		state.mySettings = data.my_settings || { text_size: 14, theme_a: '#2563eb', theme_b: '#0b1220', nameplate: '', auto_purge: false };
		if (state.mySettings.nameplate) state.me.nameplate = state.mySettings.nameplate;
		applyUserSettings();

		if (state.active) {
			if (state.active.kind === 'channel') {
				const found = findChannel(state.active.conversationId);
				if (!found) {
					state.active = null;
					state.messages = [];
					state.messageIds.clear();
				} else {
					state.active = {
						...state.active,
						name: found.channel.name,
						topic: found.channel.topic,
						serverId: found.server.id,
						serverName: found.server.name
					};
				}
			} else if (state.active.kind === 'dm') {
				const dm = state.dms.find(d => d.conversation_id === state.active.conversationId);
				if (!dm) {
					state.active = null;
					state.messages = [];
					state.messageIds.clear();
				} else {
					state.active = { ...state.active, user: dm.user };
				}
			}
		}
		renderApp();
	}

	async function refreshBootstrap() {
		const data = await api('/api/bootstrap');
		applyBootstrap(data);
	}

	function findServer(id) {
		return state.servers.find(s => s.id === id) || null;
	}

	function findChannel(convID) {
		for (const server of state.servers) {
			const channel = server.channels.find(c => c.conversation_id === convID);
			if (channel) return { server, channel };
		}
		return null;
	}

	function activeServer() {
		if (!state.active || !state.active.serverId) return null;
		return findServer(state.active.serverId);
	}



	function renderApp() {
		root.replaceChildren();
		const pageTitle = state.active
			? (state.active.kind === 'dm' ? 'Direct Messages' : (state.active.serverName || 'Friends'))
			: 'Friends';
		const titlebar = h('div', { class: 'dc-titlebar' },
			h('div', { class: 'dc-titlebar-left' }, icon('chat')),
			h('div', { class: 'dc-titlebar-title' }, pageTitle)
		);
		const app = h('div', { class: 'app' },
			h('aside', { class: 'rail', id: 'rail' }),
			h('aside', { class: 'sidebar', id: 'sidebar' }),
			h('main', { class: 'main', id: 'main' }),
			h('aside', { class: 'members', id: 'members' })
		);
		root.append(h('div', { class: 'app-shell' }, titlebar, app));
		renderRail();
		renderSidebar();
		renderMain();
		renderMembers();
	}

	function renderRail() {
		const rail = document.getElementById('rail');
		if (!rail) return;
		rail.replaceChildren();
		const srv = activeServer();
		const home = h('button', {
			class: 'rail-btn home' + (!srv ? ' active' : ''),
			title: 'Direct Messages',
			onclick: goHome
		}, icon('chat'));
		if (!srv) home.append(h('span', { class: 'rail-pill' }));
		rail.append(h('div', { class: 'rail-home' }, home));
		rail.append(h('div', { class: 'rail-sep' }));
		for (const server of state.servers) {
			const iconEl = server.icon_url
				? h('img', { class: 'server-icon-img', src: server.icon_url, alt: '' })
				: h('span', { class: 'server-initial' }, initials(server.name));
			const btn = h('button', {
				class: 'rail-btn server' + (srv && srv.id === server.id ? ' active' : ''),
				title: server.name,
				onclick: () => openServer(server)
			}, iconEl);
			if (srv && srv.id === server.id) btn.append(h('span', { class: 'rail-pill' }));
			if (server.channels.some(c => state.unread.has(c.conversation_id))) {
				btn.append(h('span', { class: 'rail-unread' }));
			}
			rail.append(btn);
		}
		rail.append(h('button', {
			class: 'rail-btn add',
			title: 'Add a server',
			onclick: addServerModal
		}, '+'));
	}

	function renderSidebar() {
		const sb = document.getElementById('sidebar');
		if (!sb) return;
		const scrollTop = sb.querySelector('.sidebar-scroll')?.scrollTop || 0;
		sb.replaceChildren();
		const srv = activeServer();
		const top = h('div', { class: 'sidebar-top' + (srv ? ' server-top' : '') });
		const scroll = h('div', { class: 'sidebar-scroll' });
		sb.append(top, scroll);
		const voicePanel = voiceStatusPanel();
		if (voicePanel) sb.append(voicePanel);
		sb.append(userPanel());

		if (srv) {
			top.append(h('button', {
				class: 'server-header',
				title: 'Server menu',
				onclick: () => openServerMenu(srv)
			}, h('span', { class: 'name' }, srv.name), icon('chevron', 'chevron')));

			const menu = h('div', { class: 'server-menu' },
				serverMenuItem('calendar', 'Events', () => toast('Events are not in adachat yet :3')),
				serverMenuItem('threads', 'Channels & Roles', () => openServerSettings(srv)),
				serverMenuItem('users', 'Members', () => openServerSettings(srv))
			);
			scroll.append(menu);

			const canManage = srv.role === 'owner' || srv.role === 'admin';
			const textChannels = srv.channels.filter(c => c.kind !== 'voice');
			const voiceChannels = srv.channels.filter(c => c.kind === 'voice');

			const makeCategory = (label, kind, channels) => {
				const list = h('div', { class: 'channel-list' });
				const chevron = icon('chevron', 'category-chevron');
				const category = h('button', {
					class: 'channel-category',
					onclick: () => {
						list.classList.toggle('collapsed');
						chevron.classList.toggle('collapsed');
					}
				}, chevron, h('span', {}, label));
				const categoryRow = h('div', { class: 'channel-category-row' }, category,
					canManage ? h('button', {
						class: 'category-add',
						title: `Create ${kind} channel`,
						onclick: () => channelModal(srv, kind)
					}, icon('plus')) : null
				);
				scroll.append(categoryRow, list);
				return list;
			};

			const textList = makeCategory('Text Channels', 'text', textChannels);
			for (const ch of textChannels) {
				const active = state.active && state.active.kind === 'channel' && state.active.conversationId === ch.conversation_id;
				const row = h('button', {
					class: 'channel' + (active ? ' active' : ''),
					onclick: () => openConversation({
						kind: 'channel',
						conversationId: ch.conversation_id,
						name: ch.name,
						topic: ch.topic,
						serverId: srv.id,
						serverName: srv.name
					})
				}, h('span', { class: 'channel-icon' }, '#'), h('span', { class: 'name' }, ch.name));
				if (state.unread.has(ch.conversation_id)) row.append(h('span', { class: 'badge dot' }));
				textList.append(row);
			}

			const voiceList = makeCategory('Voice Channels', 'voice', voiceChannels);
			for (const ch of voiceChannels) {
				const active = state.active && state.active.kind === 'voice' && state.active.voiceChannelId === ch.id;
				const row = h('button', {
					class: 'channel voice-channel' + (active ? ' active' : ''),
					onclick: () => openVoiceChannel(ch, srv)
				}, icon('speaker', 'voice-icon'), h('span', { class: 'name' }, ch.name));
				voiceList.append(row);
				const participants = state.voiceRooms.get(ch.id) || [];
				if (participants.length) {
					const list = h('div', { class: 'voice-members' });
					for (const p of participants) list.append(voiceParticipantRow(p, srv));
					voiceList.append(list);
				}
			}
			scroll.append(h('button', {
				class: 'invite-row',
				onclick: () => inviteModal(srv)
			}, icon('users'), h('span', {}, 'Invite people'), h('span', { class: 'invite-code' }, srv.invite_code)));
		} else {
			const searchInput = h('input', {
				type: 'text',
				placeholder: 'Find or start a conversation',
				autocomplete: 'off',
				value: state.dmSearch || ''
			});
			searchInput.addEventListener('input', () => {
				state.dmSearch = searchInput.value;
				const q = searchInput.value.trim().toLowerCase();
				sb.querySelectorAll('.dm-row').forEach(row => {
					row.classList.toggle('hidden', q && !(row.dataset.search || '').includes(q));
				});
			});
			top.append(h('div', { class: 'sidebar-search' }, icon('search'), searchInput));

			const friendsActive = !state.active;
			scroll.append(h('button', {
				class: 'side-item' + (friendsActive ? ' active' : ''),
				onclick: () => { state.friendsTab = 'online'; goHome(); }
			}, icon('users'), h('span', { class: 'label' }, 'Friends'), state.requests.length ? h('span', { class: 'badge' }, String(state.requests.length)) : null));
			const dmHeader = h('div', { class: 'sidebar-title dm-title' },
				h('span', {}, 'Direct Messages'),
				h('button', { class: 'title-add', title: 'Add friend', onclick: () => { state.friendsTab = 'add'; goHome(); } }, icon('plus'))
			);
			scroll.append(dmHeader);
			for (const dm of state.dms) {
				const active = state.active && state.active.conversationId === dm.conversation_id;
				const name = h('div', { class: 'dm-name' }, displayName(dm.user));
				if (dm.user.nameplate) name.style.color = dm.user.nameplate;
				const row = h('button', {
					class: 'dm-row' + (active ? ' active' : ''),
					dataset: { search: `${displayName(dm.user)} ${dm.user.username}`.toLowerCase() },
					onclick: () => openConversation({ kind: 'dm', conversationId: dm.conversation_id, user: dm.user, name: dm.user.username })
				}, avatar(dm.user, 32),
					h('div', { class: 'dm-meta' }, name, h('div', { class: 'dm-sub' }, statusLabel(statusFor(dm.user.id))))
				);
				if (state.dmSearch && !row.dataset.search.includes(state.dmSearch.trim().toLowerCase())) row.classList.add('hidden');
				const n = state.unread.get(dm.conversation_id) || 0;
				if (n > 0) row.append(h('span', { class: 'badge' }, n > 9 ? '9+' : String(n)));
				scroll.append(row);
			}
		}

		const newScroll = sb.querySelector('.sidebar-scroll');
		if (newScroll) newScroll.scrollTop = scrollTop;
	}

	function serverMenuItem(iconName, label, onClick) {
		return h('button', { class: 'server-menu-item', onclick: onClick }, icon(iconName), h('span', {}, label));
	}

	function userPanel() {
		if (!state.me) return h('div');
		const av = avatar(state.me, 32);
		av.classList.add('clickable');
		av.addEventListener('click', () => openProfile(state.me.id));
		const userName = h('div', { class: 'user-name' }, displayName(state.me));
		if (state.me.nameplate) userName.style.color = state.me.nameplate;
		const meta = h('div', { class: 'user-meta clickable', onclick: () => openProfile(state.me.id) },
			userName,
			h('div', { class: 'user-tag' }, '@' + state.me.username)
		);
		return h('div', { class: 'user-panel' },
			av,
			meta,
			h('div', { class: 'user-actions' },
				h('button', {
					class: 'user-icon' + (state.voice.muted ? ' active' : ''),
					title: state.voice.muted ? 'Unmute' : 'Mute',
					onclick: toggleVoiceMute
				}, icon('mic')),
				h('button', {
					class: 'user-icon' + (state.voice.deafened ? ' active' : ''),
					title: state.voice.deafened ? 'Undeafen' : 'Deafen',
					onclick: toggleVoiceDeafen
				}, icon('headphones')),
				h('button', {
					class: 'user-icon',
					title: 'User settings',
					onclick: () => openUserSettings('profile')
				}, icon('settings'))
			)
		);
	}

	function openServerMenu(srv) {
		const canManage = srv.role === 'owner' || srv.role === 'admin';
		const body = h('div', { class: 'server-menu-modal' },
			h('button', { class: 'server-menu-row', onclick: () => { m.close(); inviteModal(srv); } }, icon('users'), 'Invite people'),
			canManage ? h('button', { class: 'server-menu-row', onclick: () => { m.close(); openServerSettings(srv); } }, icon('settings'), 'Server settings') : null,
			canManage ? h('button', { class: 'server-menu-row', onclick: () => { m.close(); channelModal(srv); } }, icon('plus'), 'Create channel') : null
		);
		const m = showModal({
			title: srv.name,
			subtitle: 'Server menu',
			body,
			actions: [{ label: 'Close', onClick: () => m.close() }]
		});
	}

	function renderMain() {
		const main = document.getElementById('main');
		if (!main) return;
		main.replaceChildren();
		if (state.active?.kind === 'voice') {
			main.append(buildVoiceRoom());
			return;
		}
		if (state.active) {
			main.append(buildChat());
			renderMessages();
			renderTyping();
		} else {
			main.append(buildFriends());
		}
	}



	function buildChat() {
		const active = state.active;
		const channel = active.kind === 'channel';
		const srv = activeServer();
		const dmAvatar = !channel ? avatar(active.user, 28, { status: false }) : null;
		if (dmAvatar) {
			dmAvatar.classList.add('clickable');
			dmAvatar.addEventListener('click', () => openProfile(active.user.id));
		}
		const titleEl = h('div', { class: 'chat-title' },
			channel ? h('span', { class: 'channel-hash' }, '#') : null,
			channel ? active.name : displayName(active.user)
		);
		if (!channel) {
			titleEl.classList.add('clickable');
			if (active.user.nameplate) titleEl.style.color = active.user.nameplate;
			titleEl.addEventListener('click', () => openProfile(active.user.id));
		}
		const headerAction = (iconName, title, onClick) => h('button', {
			class: 'chat-header-icon',
			title,
			onclick: onClick
		}, icon(iconName));
		const header = h('div', { class: 'chat-header' },
			h('button', {
				class: 'icon-btn mobile-toggle',
				title: 'Channels',
				onclick: () => document.getElementById('sidebar')?.classList.toggle('open')
			}, icon('menu')),
			dmAvatar,
			titleEl,
			h('div', { class: 'chat-header-actions' },
				channel
					? headerAction('threads', 'Threads', () => toast('threads are not in adachat yet :3'))
					: headerAction('phone',
						state.dmCall.status !== 'idle' && state.dmCall.conversationId === active.conversationId ? 'End Call' : 'Start Voice Call',
						() => {
							if (state.dmCall.status !== 'idle' && state.dmCall.conversationId === active.conversationId) {
								hangupDMCall();
							} else {
								startDMCall(active.user, active.conversationId);
							}
						}),
				channel
					? headerAction('bell', 'Notification Settings', () => toast('notification settings are not in adachat yet :3'))
					: headerAction('video', 'Start Video Call', () => toast('DM video calls are coming soon, meow :3')),
				headerAction('pin', 'Pinned Messages', openPinned),
				headerAction('users', channel ? 'Member List' : 'Profile', () => {
					if (channel) document.getElementById('members')?.scrollIntoView({ behavior: 'smooth' });
					else openProfile(active.user.id);
				}),
				headerAction('search', 'Search', () => toast('search is not in adachat yet :3')),
				channel ? null : headerAction('inbox', 'Inbox', () => toast('inbox is not in adachat yet :3'))
			)
		);

		const isEditing = !!state.editingMessage;
		const messages = h('div', { class: 'messages' });
		const typing = h('div', { class: 'typing', id: 'typing' });
		const ta = h('textarea', {
			rows: '1',
			maxlength: '4000',
			placeholder: isEditing ? 'Editing message…' : (channel ? `Message #${active.name}` : `Message @${displayName(active.user)}`)
		});
		ta.value = state.draft;
		ta.addEventListener('input', () => {
			state.draft = ta.value;
			autoGrow(ta);
			sendTyping();
		});
		ta.addEventListener('keydown', e => {
			if (e.key === 'Enter' && !e.shiftKey) {
				e.preventDefault();
				sendMessage();
				return;
			}
			if (e.key === 'ArrowUp' && ta.value === '' && !state.editingMessage && !state.replyTo) {
				e.preventDefault();
				startEditLast();
				return;
			}
			if (e.key === 'Escape' && state.editingMessage) {
				e.preventDefault();
				cancelEdit();
			}
		});
		const replyBar = state.replyTo && !isEditing
			? h('div', { class: 'reply-bar' },
				icon('reply'),
				h('div', { class: 'reply-bar-text' },
					h('div', { class: 'reply-bar-author' }, displayName(state.replyTo.sender)),
					h('div', { class: 'reply-bar-snippet' }, previewText(state.replyTo.content))
				),
				h('button', {
					class: 'icon-btn',
					type: 'button',
					title: 'Cancel reply',
					onclick: () => { state.replyTo = null; renderMain(); }
				}, icon('x'))
			)
			: null;
		const editBar = isEditing
			? h('div', { class: 'reply-bar edit-bar' },
				icon('edit'),
				h('div', { class: 'reply-bar-text' },
					h('div', { class: 'reply-bar-author' }, 'Editing message'),
					h('div', { class: 'reply-bar-snippet' }, previewText(state.editingMessage.content))
				),
				h('button', {
					class: 'icon-btn',
					type: 'button',
					title: 'Cancel edit',
					onclick: cancelEdit
				}, icon('x'))
			)
			: null;
		const pending = h('div', { class: 'pending-files', id: 'pending-files' });
		renderPendingFiles(pending);
		const fileInput = h('input', { type: 'file', multiple: true, class: 'attach-input' });
		const attach = isEditing ? null : h('label', {
			class: 'attach-btn',
			title: 'Upload files (50MB total, 5 max)',
			'aria-label': 'Attach files'
		}, fileInput, icon('plus'));
		fileInput.addEventListener('change', () => {
			addPendingFiles([...fileInput.files]);
			fileInput.value = '';
			renderPendingFiles(pending);
		});
		const composerAction = (iconName, title, onClick) => h('button', {
			class: 'composer-action',
			type: 'button',
			title,
			onclick: onClick || (() => toast(`${title} is not in adachat yet :3`))
		}, icon(iconName));
		const form = h('form', {
			class: 'composer',
			onsubmit: e => { e.preventDefault(); sendMessage(); }
		}, attach, ta,
			h('div', { class: 'composer-actions' },
				composerAction('smile', 'Emoji', e => openComposerPicker(e.currentTarget, 'emoji', ta)),
				composerAction('gif', 'GIF', e => openComposerPicker(e.currentTarget, 'gif', ta)),
				composerAction('sticker', 'Stickers', e => openComposerPicker(e.currentTarget, 'stickers', ta)),
				h('button', { class: 'send-btn', type: 'submit', title: isEditing ? 'Save' : 'Send' }, icon('send'))
			)
		);
		setTimeout(() => autoGrow(ta), 0);

		return h('div', { class: 'chat' },
			header,
			dmCallBar(),
			messages,
			typing,
			h('div', { class: 'composer-wrap' }, editBar, replyBar, pending, form)
		);
	}

	function startEditLast() {
		if (!state.active) return;
		const mine = [...state.messages].reverse().find(m => m.sender.id === state.me.id);
		if (!mine) {
			toast('No message to edit');
			return;
		}
		state.editingMessage = mine;
		state.replyTo = null;
		state.pendingFiles = [];
		state.draft = mine.content;
		renderMain();
		setTimeout(() => {
			const ta = document.querySelector('.composer textarea');
			if (ta) {
				ta.focus();
				ta.setSelectionRange(ta.value.length, ta.value.length);
			}
		}, 0);
	}

	function cancelEdit() {
		state.editingMessage = null;
		state.draft = '';
		renderMain();
	}

	function formatBytes(n) {
		if (n < 1024) return n + ' B';
		if (n < 1024 * 1024) return (n / 1024).toFixed(1) + ' KB';
		return (n / (1024 * 1024)).toFixed(1) + ' MB';
	}

	function addPendingFiles(files) {
		const next = state.pendingFiles.slice();
		for (const f of files) {
			if (next.length >= 5) {
				toast('At most 5 files per message');
				break;
			}
			if (f.size > 50 * 1024 * 1024) {
				toast(`${f.name} is larger than 50MB`);
				continue;
			}
			next.push(f);
		}
		const total = next.reduce((sum, f) => sum + f.size, 0);
		if (total > 50 * 1024 * 1024) {
			toast('Files must total 50MB or less');
			return;
		}
		state.pendingFiles = next;
	}

	function renderPendingFiles(container) {
		if (!container) return;
		container.replaceChildren();
		for (let i = 0; i < state.pendingFiles.length; i++) {
			const f = state.pendingFiles[i];
			const chip = h('div', { class: 'pending-file' },
				icon('paperclip'),
				h('span', { class: 'pending-name' }, f.name),
				h('span', { class: 'pending-size' }, formatBytes(f.size)),
				h('button', {
					class: 'icon-btn',
					type: 'button',
					title: 'Remove',
					onclick: () => {
						state.pendingFiles.splice(i, 1);
						renderPendingFiles(document.getElementById('pending-files'));
					}
				}, icon('x'))
			);
			container.append(chip);
		}
	}

	function autoGrow(ta) {
		ta.style.height = 'auto';
		ta.style.height = Math.min(ta.scrollHeight, 150) + 'px';
	}

	function attachmentsEl(attachments) {
		if (!attachments || attachments.length === 0) return null;
		const wrap = h('div', { class: 'attachments' });
		for (const at of attachments) {
			const ctype = at.content_type || '';
			if (ctype.startsWith('image/')) {
				const img = h('img', { class: 'attachment-image', src: at.url, alt: at.filename, loading: 'lazy' });
				img.addEventListener('error', () => {
					img.replaceWith(h('div', { class: 'attachment-expired' }, 'This attachment expired or was deleted.'));
				}, { once: true });
				wrap.append(h('a', { class: 'attachment-link', href: at.url, target: '_blank', rel: 'noopener' }, img));
			} else if (ctype.startsWith('video/')) {
				wrap.append(h('video', { class: 'attachment-video', src: at.url, controls: true, preload: 'metadata' }));
			} else if (ctype.startsWith('audio/')) {
				wrap.append(h('audio', { class: 'attachment-audio', src: at.url, controls: true, preload: 'metadata' }));
			} else {
				wrap.append(h('a', { class: 'attachment-file', href: at.url, target: '_blank', rel: 'noopener' },
					icon('paperclip'),
					h('span', { class: 'attachment-name' }, at.filename),
					h('span', { class: 'attachment-size' }, formatBytes(at.size))
				));
			}
		}
		return wrap;
	}

	function reactionsEl(msg) {
		if (!msg.reactions || msg.reactions.length === 0) return null;
		const wrap = h('div', { class: 'reactions' });
		for (const r of msg.reactions) {
			wrap.append(h('button', {
				class: 'reaction-pill' + (r.me ? ' me' : ''),
				title: 'Toggle reaction',
				onclick: () => toggleReaction(msg, r.emoji)
			}, h('span', {}, r.emoji), h('span', { class: 'reaction-count' }, String(r.count))));
		}
		return wrap;
	}

	async function toggleReaction(msg, emoji) {
		try {
			const res = await api('/api/messages/' + msg.id + '/reactions', {
				method: 'POST',
				body: { emoji }
			});
			applyReaction(msg.id, res.emoji, res.count, res.me);
			renderMessages();
		} catch (err) {
			toast(err.message);
		}
	}

	function applyReaction(messageID, emoji, count, me) {
		const msg = state.messages.find(m => m.id === messageID);
		if (!msg) return;
		const arr = msg.reactions || [];
		const existing = arr.find(r => r.emoji === emoji);
		if (count <= 0) {
			msg.reactions = arr.filter(r => r.emoji !== emoji);
			return;
		}
		if (existing) {
			existing.count = count;
			existing.me = !!me;
		} else {
			arr.push({ emoji, count, me: !!me });
			msg.reactions = arr;
		}
	}

	function openReactionPicker(e, msg) {
		closeContextMenus();
		document.querySelectorAll('.emoji-picker').forEach(x => x.remove());
		const picker = h('div', { class: 'emoji-picker' });
		const emojis = ['❤️', '🎉', '😢', '😮', '🔥', '👀', '✅', '❌', ':3' ];
		for (const emoji of emojis) {
			const btn = h('button', { class: 'emoji-choice', type: 'button' }, emoji);
			btn.addEventListener('click', () => {
				picker.remove();
				toggleReaction(msg, emoji);
			});
			picker.append(btn);
		}
		const x = e && e.clientX ? Math.min(e.clientX, window.innerWidth - 260) : window.innerWidth / 2 - 120;
		const y = e && e.clientY ? Math.min(e.clientY, window.innerHeight - 120) : window.innerHeight / 2 - 60;
		picker.style.left = Math.max(8, x) + 'px';
		picker.style.top = Math.max(8, y) + 'px';
		document.body.append(picker);
		setTimeout(() => document.addEventListener('click', () => picker.remove(), { once: true }), 0);
	}

	function messageEl(msg, compact) {
		const av = avatar(msg.sender, 38);
		av.classList.add('msg-avatar', 'clickable');
		av.addEventListener('click', () => openProfile(msg.sender.id, state.active?.serverId));
		const srv = activeServer();
		const member = srv ? srv.members.find(m => m.id === msg.sender.id) : null;
		const roleColor = member ? (member.role_color || (member.role === 'owner' ? '#60a5fa' : member.role === 'admin' ? '#c4b5fd' : member.role === 'mod' ? '#fbbf24' : '')) : '';
		const author = h('span', { class: 'msg-author clickable' }, displayName(msg.sender));
		const authorColor = nameColor(msg.sender, roleColor);
		if (authorColor) author.style.color = authorColor;
		author.addEventListener('click', () => openProfile(msg.sender.id, state.active?.serverId));
		const badgeColor = (member && member.role_color) || '#8d99ad';
		const roleBadge = member && member.role_name
			? h('span', {
				class: 'msg-role',
				style: `color:${badgeColor};border-color:${badgeColor}55;background:${badgeColor}14`
			}, member.role_name)
			: null;
		const mobile = h('span', {
			class: 'msg-mobile' + (state.mobile.has(msg.sender.id) ? '' : ' hidden'),
			title: 'On mobile',
			dataset: { userMobile: String(msg.sender.id) }
		}, icon('phone'));
		const head = h('div', { class: 'msg-head' },
			author,
			roleBadge,
			mobile,
			h('span', { class: 'msg-time' }, formatTime(msg.created_at) + (msg.edited_at ? ' (edited)' : '')),
			msg.pinned ? h('span', { class: 'pinned-mark', title: 'Pinned message' }, icon('pin')) : null
		);
		const text = h('div', { class: 'msg-text' });
		if (member && member.role_color) text.style.color = member.role_color;
		renderMarkdown(text, msg.content || '');
		const reply = msg.reply_to
			? h('div', { class: 'reply-preview', onclick: () => scrollToMessage(msg.reply_to.id) },
				icon('reply'),
				h('span', { class: 'reply-preview-author' }, displayName(msg.reply_to.sender)),
				h('span', { class: 'reply-preview-text' }, previewText(msg.reply_to.content))
			)
			: null;
		const actions = h('div', { class: 'msg-actions' },
			h('button', {
				class: 'msg-action-btn',
				title: 'Add reaction',
				onclick: e => { e.stopPropagation(); openReactionPicker(e, msg); }
			}, icon('smile')),
			h('button', {
				class: 'msg-action-btn',
				title: 'Message actions',
				onclick: e => { e.stopPropagation(); openMessageMenu(e, msg); }
			}, icon('more'))
		);
		const row = h('div', { class: 'msg' + (compact ? ' compact' : ''), dataset: { id: String(msg.id) } },
			av,
			h('div', { class: 'msg-body' }, reply, head, text, attachmentsEl(msg.attachments), reactionsEl(msg)),
			actions
		);
		row.addEventListener('contextmenu', e => {
			e.preventDefault();
			openMessageMenu(e, msg);
		});
		return row;
	}

	function renderMessages(opts = {}) {
		const el = document.querySelector('.messages');
		if (!el) return;
		const nearBottom = el.scrollHeight - el.scrollTop - el.clientHeight < 110;
		el.replaceChildren();
		el.onscroll = () => {
			if (el.scrollTop < 60) loadOlder();
		};

		if (state.messagesLoading) {
			el.append(h('div', { class: 'main-loading' }, 'Loading messages…'));
			return;
		}
		if (state.messages.length === 0) {
			const name = state.active?.kind === 'channel' ? '#' + state.active.name : '@' + displayName(state.active?.user);
			el.append(h('div', { class: 'empty-chat' }, `This is the beginning of ${name}. Say hi!`));
			return;
		}

		let lastDay = null;
		let lastSender = null;
		let lastTs = 0;
		for (const msg of state.messages) {
			const key = dayKey(msg.created_at);
			if (key !== lastDay) {
				el.append(h('div', { class: 'date-divider' }, dayLabel(msg.created_at)));
				lastDay = key;
				lastSender = null;
			}
			const compact = !msg.reply_to && lastSender === msg.sender.id && msg.created_at - lastTs < 300;
			el.append(messageEl(msg, compact));
			lastSender = msg.sender.id;
			lastTs = msg.created_at;
		}

		if (opts.preserve) return;
		if (opts.force || state.forceScroll || nearBottom) {
			el.scrollTop = el.scrollHeight;
			state.forceScroll = false;
		}
	}

	function renderTyping() {
		const el = document.getElementById('typing');
		if (!el || !state.active) return;
		const now = Date.now();
		const names = [];
		for (const [conv, entry] of state.typing) {
			if (entry.until < now) {
				state.typing.delete(conv);
				continue;
			}
			if (conv === state.active.conversationId) names.push(entry.username);
		}
		if (names.length === 0) {
			el.textContent = '';
		} else if (names.length === 1) {
			el.textContent = `${names[0]} is typing…`;
		} else {
			el.textContent = `${names.slice(0, 3).join(', ')} are typing…`;
		}
	}

	async function openConversation(conv) {
		if (state.active && state.active.conversationId === conv.conversationId) return;
		state.active = conv;
		state.messages = [];
		state.messageIds.clear();
		state.messagesLoading = true;
		state.forceScroll = true;
		state.draft = '';
		state.pendingFiles = [];
		state.replyTo = null;
		state.editingMessage = null;
		state.unread.delete(conv.conversationId);
		state.typing.delete(conv.conversationId);
		document.getElementById('sidebar')?.classList.remove('open');
		const target = conv.kind === 'dm' ? '#/dm/' + conv.conversationId : '#/channel/' + conv.conversationId;
		if (location.hash !== target) history.pushState(null, '', target);
		renderApp();
		try {
			const data = await api(`/api/conversations/${conv.conversationId}/messages`);
			if (!state.active || state.active.conversationId !== conv.conversationId) return;
			state.messages = data.messages || [];
			state.messageIds = new Set(state.messages.map(m => m.id));
			state.messagesLoading = false;
			renderMain();
			renderMembers();
		} catch (err) {
			if (!state.active || state.active.conversationId !== conv.conversationId) return;
			state.messagesLoading = false;
			renderMain();
			toast(err.message || 'could not load messages');
		}
	}

	async function loadOlder() {
		if (!state.active || state.loadingOlder || state.messages.length === 0) return;
		const el = document.querySelector('.messages');
		if (!el) return;
		state.loadingOlder = true;
		const first = state.messages[0].id;
		const prevHeight = el.scrollHeight;
		const prevTop = el.scrollTop;
		try {
			const data = await api(`/api/conversations/${state.active.conversationId}/messages?before=${first}`);
			if (!state.active || !data.messages || data.messages.length === 0) return;
			const fresh = data.messages.filter(m => !state.messageIds.has(m.id));
			for (const m of fresh) state.messageIds.add(m.id);
			state.messages = fresh.concat(state.messages);
			renderMessages({ preserve: true });
			const el2 = document.querySelector('.messages');
			if (el2) el2.scrollTop = el2.scrollHeight - prevHeight + prevTop;
		} catch (err) {
			toast(err.message || 'could not load older messages');
		} finally {
			state.loadingOlder = false;
		}
	}

	async function sendMessage() {
		if (!state.active || state.active.kind === 'voice' || state.sending) return;
		if (state.editingMessage) {
			const content = state.draft.trim();
			if (!content) return;
			state.sending = true;
			try {
				const res = await api('/api/messages/' + state.editingMessage.id, {
					method: 'PATCH',
					body: { content }
				});
				applyEditedMessage(res.message);
				state.editingMessage = null;
				state.draft = '';
				renderMain();
				toast('Message edited', 'ok');
			} catch (err) {
				toast(err.message);
			} finally {
				state.sending = false;
			}
			return;
		}
		const content = state.draft.trim();
		const files = state.pendingFiles.slice();
		const replyToID = state.replyTo ? state.replyTo.id : 0;
		if (!content && files.length === 0) return;
		state.sending = true;
		try {
			let body;
			if (files.length > 0) {
				body = new FormData();
				body.append('content', content);
				body.append('reply_to_id', String(replyToID));
				for (const f of files) body.append('files', f);
			} else {
				body = { content, reply_to_id: replyToID };
			}
			const data = await api(`/api/conversations/${state.active.conversationId}/messages`, {
				method: 'POST',
				body
			});
			state.draft = '';
			state.pendingFiles = [];
			state.replyTo = null;
			document.querySelector('.reply-bar')?.remove();
			const ta = document.querySelector('.composer textarea');
			if (ta) {
				ta.value = '';
				autoGrow(ta);
			}
			renderPendingFiles(document.getElementById('pending-files'));
			if (data && data.message) addMessage(data.message);
		} catch (err) {
			toast(err.message || 'could not send message');
		} finally {
			state.sending = false;
		}
	}

	function addMessage(msg) {
		if (!msg || !msg.id) return;
		if (state.messageIds.has(msg.id)) return;
		state.messageIds.add(msg.id);
		state.messages.push(msg);
		if (state.messages.length > 300) {
			const dropped = state.messages.splice(0, state.messages.length - 300);
			for (const m of dropped) state.messageIds.delete(m.id);
		}
		if (state.active && state.active.conversationId === msg.conversation_id) {
			if (state.active.kind === 'dm') {
				const dm = state.dms.find(d => d.conversation_id === msg.conversation_id);
				if (dm) dm.last_at = msg.created_at;
			}
			renderMessages();
		}
	}

	function sendTyping() {
		if (!state.active || state.active.kind === 'voice' || !state.ws || state.ws.readyState !== WebSocket.OPEN) return;
		const now = Date.now();
		if (now - state.lastTypingAt < 2000) return;
		state.lastTypingAt = now;
		try {
			state.ws.send(JSON.stringify({ type: 'typing', conversation_id: state.active.conversationId }));
		} catch {}
	}



	function insertComposerText(textarea, text) {
		const start = textarea.selectionStart ?? textarea.value.length;
		const end = textarea.selectionEnd ?? textarea.value.length;
		textarea.value = textarea.value.slice(0, start) + text + textarea.value.slice(end);
		textarea.selectionStart = textarea.selectionEnd = start + text.length;
		textarea.focus();
		textarea.dispatchEvent(new Event('input', { bubbles: true }));
	}

	function openComposerPicker(anchor, initialTab, textarea) {
		closeContextMenus();
		document.querySelectorAll('.composer-picker').forEach(el => el.remove());
		const validTabs = ['emoji', 'stickers', 'gif'];
		let tab = validTabs.includes(initialTab) ? initialTab : 'emoji';
		let gifQuery = '';
		let gifTimer = null;
		let gifToken = 0;
		const body = h('div', { class: 'composer-picker-body' });
		const tabs = h('div', { class: 'composer-picker-tabs' });
		const picker = h('div', { class: 'composer-picker' });
		const close = () => {
			clearTimeout(gifTimer);
			picker.remove();
			document.removeEventListener('keydown', onKey);
		};
		const onKey = e => { if (e.key === 'Escape') close(); };

		const emojiTab = () => {
			const grid = h('div', { class: 'emoji-grid' });
			for (const emoji of STANDARD_EMOJIS) {
				const btn = h('button', { class: 'emoji-choice', title: emoji }, emoji);
				btn.addEventListener('click', () => {
					insertComposerText(textarea, emoji);
					close();
				});
				grid.append(btn);
			}
			body.append(grid);
			for (const group of mediaGroups('emoji')) {
				body.append(h('div', { class: 'picker-section-title' }, group.server.name));
				const customGrid = h('div', { class: 'emoji-grid custom-emoji-grid' });
				for (const emoji of group.items) {
					const btn = h('button', { class: 'emoji-choice custom-emoji-choice', title: `:${emoji.name}:` },
						h('img', { src: emoji.url, alt: emoji.name, loading: 'lazy' })
					);
					btn.addEventListener('click', () => {
						insertComposerText(textarea, `:${emoji.name}: `);
						close();
					});
					customGrid.append(btn);
				}
				body.append(customGrid);
			}
		};

		const stickerTab = () => {
			const groups = mediaGroups('sticker');
			if (!groups.length) {
				body.append(h('div', { class: 'picker-empty' }, 'no stickers yet, meow :3 upload some in Server Settings'));
				return;
			}
			for (const group of groups) {
				body.append(h('div', { class: 'picker-section-title' }, group.server.name));
				const grid = h('div', { class: 'sticker-grid' });
				for (const sticker of group.items) {
					const btn = h('button', { class: 'sticker-choice', title: sticker.name },
						h('img', { src: sticker.url, alt: sticker.name, loading: 'lazy' })
					);
					btn.addEventListener('click', () => {
						close();
						sendMediaAttachment(sticker.url, sticker.name || 'sticker', sticker.content_type);
					});
					grid.append(btn);
				}
				body.append(grid);
			}
		};

		const gifTab = () => {
			const input = h('input', {
				type: 'text',
				class: 'gif-search-input',
				placeholder: 'Search KLIPY',
				value: gifQuery
			});
			const status = h('div', { class: 'picker-empty' });
			const grid = h('div', { class: 'gif-grid' });
			const load = async () => {
				const token = ++gifToken;
				grid.replaceChildren();
				status.textContent = 'loading gifs…';
				try {
					const results = await api('/api/klipy/search?q=' + encodeURIComponent(gifQuery));
					if (token !== gifToken) return;
					status.textContent = '';
					if (!results || results.length === 0) {
						status.textContent = 'no gifs found, meow';
						return;
					}
					for (const gif of results) {
						const btn = h('button', { class: 'gif-choice', title: gif.description || 'Send GIF' },
							h('img', { src: gif.tiny, alt: gif.description || '', loading: 'lazy' })
						);
						btn.addEventListener('click', () => {
							close();
							sendMediaAttachment(gif.gif, 'klipy-' + (gif.id || Date.now()), 'image/gif');
						});
						grid.append(btn);
					}
				} catch (err) {
					if (token !== gifToken) return;
					status.textContent = err.message || 'could not load gifs';
				}
			};
			input.addEventListener('input', () => {
				gifQuery = input.value;
				clearTimeout(gifTimer);
				gifTimer = setTimeout(load, 350);
			});
			body.append(input, status, grid);
			load();
		};

		const paint = () => {
			tabs.replaceChildren(...[['emoji', 'Emoji'], ['stickers', 'Stickers'], ['gif', 'GIF']].map(([id, label]) =>
				h('button', {
					class: 'composer-picker-tab' + (tab === id ? ' active' : ''),
					onclick: () => { tab = id; paint(); }
				}, label)
			));
			body.replaceChildren();
			if (tab === 'emoji') emojiTab();
			else if (tab === 'stickers') stickerTab();
			else gifTab();
		};
		paint();
		picker.append(tabs, body);
		const rect = anchor.getBoundingClientRect();
		picker.style.left = Math.max(8, Math.min(rect.left, window.innerWidth - 310)) + 'px';
		picker.style.bottom = Math.max(8, window.innerHeight - rect.top + 8) + 'px';
		document.body.append(picker);
		document.addEventListener('keydown', onKey);
		setTimeout(() => {
			const outside = e => {
				if (!e.target.isConnected) return;
				if (!picker.contains(e.target)) {
					close();
					document.removeEventListener('click', outside);
				}
			};
			document.addEventListener('click', outside);
		}, 0);
	}

	function extensionForType(type) {
		const t = String(type || '').toLowerCase();
		if (t.includes('gif')) return 'gif';
		if (t.includes('webp')) return 'webp';
		if (t.includes('jpeg') || t.includes('jpg')) return 'jpg';
		if (t.includes('mp4')) return 'mp4';
		if (t.includes('webm')) return 'webm';
		return 'png';
	}

	async function sendMediaAttachment(url, baseName, fallbackType) {
		if (!state.active || state.active.kind === 'voice' || state.sending) return;
		state.sending = true;
		try {
			const res = await fetch(url, { credentials: 'same-origin' });
			if (!res.ok) throw new Error('could not load media');
			const blob = await res.blob();
			const type = blob.type || fallbackType || 'image/png';
			const ext = extensionForType(type);
			const safeName = String(baseName || 'media').replace(/[^a-zA-Z0-9._-]+/g, '_');
			const file = new File([blob], `${safeName}.${ext}`, { type });
			const fd = new FormData();
			fd.append('content', '');
			fd.append('reply_to_id', state.replyTo ? String(state.replyTo.id) : '0');
			fd.append('files', file);
			const data = await api(`/api/conversations/${state.active.conversationId}/messages`, {
				method: 'POST',
				body: fd
			});
			state.replyTo = null;
			document.querySelector('.reply-bar')?.remove();
			if (data?.message) addMessage(data.message);
		} catch (err) {
			toast(err.message || 'could not send media');
		} finally {
			state.sending = false;
		}
	}

	function buildFriends() {
		const pending = state.requests.length;
		const tabs = [
			['online', 'Online', 0],
			['all', 'All', 0],
			['pending', 'Pending', pending]
		];
		if (canModeratePlatform()) {
			tabs.push(['members', 'Members', 0]);
			tabs.push(['reports', 'Reports', state.openReports]);
		}
		const listHost = h('div', { class: 'friends-list-host' });
		const paintBody = () => {
			listHost.replaceChildren();
			if (state.friendsTab === 'pending') listHost.append(renderPending());
			else if (state.friendsTab === 'add') listHost.append(renderAddFriend());
			else if (state.friendsTab === 'reports' && canModeratePlatform()) listHost.append(renderReports());
			else if (state.friendsTab === 'members' && canModeratePlatform()) listHost.append(renderDirectory());
			else listHost.append(renderFriendList(state.friendsTab === 'online'));
		};
		const searchInput = h('input', {
			type: 'text',
			placeholder: 'Search',
			autocomplete: 'off',
			value: state.friendSearch || ''
		});
		searchInput.addEventListener('input', () => {
			state.friendSearch = searchInput.value;
			paintBody();
		});
		const showSearch = state.friendsTab === 'online' || state.friendsTab === 'all';
		const header = h('div', { class: 'friends-header' },
			h('div', { class: 'friends-top' },
				h('button', {
					class: 'icon-btn mobile-toggle',
					title: 'Channels',
					onclick: () => document.getElementById('sidebar')?.classList.toggle('open')
				}, icon('menu')),
				h('h1', {}, 'Friends'),
				h('span', { class: 'friends-divider' }),
				h('div', { class: 'friends-tabs' }, ...tabs.map(([id, label, count]) =>
					h('button', {
						class: 'friends-tab' + (state.friendsTab === id ? ' active' : ''),
						onclick: () => { state.friendsTab = id; renderMain(); }
					}, label, count ? h('span', { class: 'badge' }, String(count)) : null)
				)),
				h('button', {
					class: 'add-friend-btn' + (state.friendsTab === 'add' ? ' active' : ''),
					onclick: () => { state.friendsTab = 'add'; renderMain(); }
				}, 'Add Friend')
			),
			showSearch ? h('div', { class: 'friends-search' },
				h('div', { class: 'search-field' }, icon('search'), searchInput)
			) : null
		);
		const body = h('div', { class: 'friends-body' });
		body.append(listHost);
		paintBody();
		return h('div', { class: 'friends' }, header, body);
	}

	function renderFriendList(onlineOnly) {
		const q = (state.friendSearch || '').trim().toLowerCase();
		const list = state.friends.filter(f => {
			if (onlineOnly && !isOnline(f.id)) return false;
			if (!q) return true;
			return displayName(f).toLowerCase().includes(q) || f.username.toLowerCase().includes(q);
		});
		if (list.length === 0) {
			if (q) {
				return h('div', { class: 'empty' },
					h('h3', {}, 'No friends match your search'),
					h('p', {}, 'Try a different name.')
				);
			}
			if (onlineOnly) {
				return h('div', { class: 'empty' },
					h('h3', {}, 'Nobody online'),
					h('p', {}, 'Check back later, or go outside for a bit.')
				);
			}
			return h('div', { class: 'empty' },
				h('h3', {}, 'go to "add friends" to send a friend req to someone!')
			);
		}
		const wrap = h('div', { class: 'friends-list' });
		wrap.append(h('div', { class: 'friends-section-title' }, onlineOnly ? `Online — ${list.length}` : `All Friends — ${list.length}`));
		for (const f of list) {
			const av = avatar(f, 32);
			av.classList.add('clickable');
			av.addEventListener('click', () => openProfile(f.id));
			const fname = h('div', { class: 'friend-name' }, displayName(f));
			if (f.nameplate) fname.style.color = f.nameplate;
			const info = h('div', { class: 'friend-info clickable' },
				fname,
				h('div', { class: 'friend-tag' }, statusLabel(statusFor(f.id)))
			);
			info.addEventListener('click', () => openProfile(f.id));
			const messageBtn = h('button', {
				class: 'friend-action',
				title: 'Message',
				onclick: e => { e.stopPropagation(); openDMWith(f); }
			}, icon('chat'));
			const moreBtn = h('button', {
				class: 'friend-action',
				title: 'More',
				onclick: e => { e.stopPropagation(); openFriendMenu(e, f); }
			}, icon('more'));
			const row = h('div', { class: 'friend-row' },
				av,
				info,
				h('div', { class: 'friend-actions' }, messageBtn, moreBtn)
			);
			row.addEventListener('click', () => openProfile(f.id));
			wrap.append(row);
		}
		return wrap;
	}

	function openFriendMenu(e, friend) {
		closeContextMenus();
		const menu = h('div', { class: 'context-menu' });
		const items = [
			{ label: 'Message', icon: 'chat', onClick: () => openDMWith(friend) },
			{ label: 'View Profile', icon: 'users', onClick: () => openProfile(friend.id) },
			{ label: 'Remove Friend', icon: 'trash', danger: true, onClick: () => confirmRemoveFriend(friend) }
		];
		for (const item of items) {
			const btn = h('button', { class: 'context-item' + (item.danger ? ' danger' : '') },
				icon(item.icon), h('span', {}, item.label));
			btn.addEventListener('click', ev => {
				ev.stopPropagation();
				closeContextMenus();
				item.onClick();
			});
			menu.append(btn);
		}
		menu.style.left = Math.max(8, Math.min(e.clientX, window.innerWidth - 220)) + 'px';
		menu.style.top = Math.max(8, Math.min(e.clientY, window.innerHeight - 160)) + 'px';
		document.body.append(menu);
		setTimeout(() => document.addEventListener('click', closeContextMenus, { once: true }), 0);
	}

	function confirmRemoveFriend(friend) {
		const modal = showModal({
			title: 'Remove Friend',
			subtitle: displayName(friend),
			body: h('p', { class: 'modal-sub' }, `Remove ${displayName(friend)} from your friends?`),
			actions: [
				{ label: 'Cancel', onClick: () => modal.close() },
				{ label: 'Remove', class: 'danger', onClick: async () => {
					try {
						await api('/api/friends/' + friend.id, { method: 'DELETE' });
						modal.close();
						await refreshBootstrap();
						toast('Friend removed', 'ok');
					} catch (err) {
						toast(err.message);
					}
				} }
			]
		});
	}

	function renderPending() {
		if (state.requests.length === 0) {
			return h('div', { class: 'empty' },
				h('h3', {}, 'No pending requests'),
				h('p', {}, 'Friend requests people send you will show up here.')
			);
		}
		const wrap = h('div');
		wrap.append(h('div', { class: 'section-label' }, 'Incoming requests'));
		for (const req of state.requests) {
			const rname = h('div', { class: 'request-name' }, displayName(req.from));
			if (req.from.nameplate) rname.style.color = req.from.nameplate;
			const row = h('div', { class: 'request-row' },
				avatar(req.from, 40),
				h('div', { class: 'request-info' },
					rname,
					h('div', { class: 'request-tag' }, '@' + req.from.username)
				),
				h('div', { class: 'request-actions' },
					h('button', {
						class: 'btn primary small',
						onclick: async (e) => {
							e.currentTarget.disabled = true;
							try {
								const res = await api('/api/friends/accept', { method: 'POST', body: { id: req.id } });
								toast('Friend added', 'ok');
								await refreshBootstrap();
								if (res && res.conversation_id) {
									const dm = state.dms.find(d => d.conversation_id === res.conversation_id);
									if (dm) openConversation({ kind: 'dm', conversationId: dm.conversation_id, user: dm.user, name: dm.user.username });
								}
							} catch (err) {
								toast(err.message);
							}
						}
					}, 'Accept'),
					h('button', {
						class: 'btn ghost small',
						onclick: async (e) => {
							e.currentTarget.disabled = true;
							try {
								await api('/api/friends/decline', { method: 'POST', body: { id: req.id } });
								await refreshBootstrap();
							} catch (err) {
								toast(err.message);
							}
						}
					}, 'Decline')
				)
			);
			wrap.append(row);
		}
		return wrap;
	}

	function renderReports() {
		const host = h('div', { class: 'reports' });
		const load = async () => {
			host.replaceChildren(h('div', { class: 'sidebar-hint' }, 'loading reports…'));
			try {
				const reports = await api('/api/reports');
				host.replaceChildren();
				if (!reports || reports.length === 0) {
					host.append(h('div', { class: 'empty' },
						h('h3', {}, 'No open reports'),
						h('p', {}, 'All clean, meow :3')
					));
					return;
				}
				for (const rep of reports) host.append(reportRow(rep, load));
			} catch (err) {
				host.replaceChildren(h('div', { class: 'empty' },
					h('h3', {}, 'Could not load reports'),
					h('p', {}, err.message || 'try again later')
				));
			}
		};
		load();
		return host;
	}

	function renderDirectory() {
		const host = h('div', { class: 'directory' });
		const input = h('input', {
			type: 'text',
			placeholder: 'Search all users…',
			autocomplete: 'off',
			value: state.directoryQuery || ''
		});
		const list = h('div', { class: 'directory-list' });
		let timer = null;
		const load = async () => {
			list.replaceChildren(h('div', { class: 'sidebar-hint' }, 'loading users…'));
			try {
				const users = await api('/api/users?q=' + encodeURIComponent(state.directoryQuery || ''));
				list.replaceChildren();
				if (!users || users.length === 0) {
					list.append(h('div', { class: 'sidebar-hint' }, 'No users found.'));
					return;
				}
				for (const user of users) list.append(directoryRow(user, load));
			} catch (err) {
				list.replaceChildren(h('div', { class: 'sidebar-hint' }, err.message || 'could not load users'));
			}
		};
		input.addEventListener('input', () => {
			state.directoryQuery = input.value;
			clearTimeout(timer);
			timer = setTimeout(load, 220);
		});
		host.append(h('div', { class: 'friends-search' },
			h('div', { class: 'search-field' }, icon('search'), input)
		), list);
		load();
		return host;
	}

	function directoryRow(user, reload) {
		const role = user.platform_role || 'user';
		const actions = h('div', { class: 'directory-actions' });
		actions.addEventListener('click', e => e.stopPropagation());
		if (isPlatformOwner() && user.id !== state.me.id && role !== 'owner') {
			const select = h('select', { class: 'input small-select' },
				h('option', { value: 'user' }, 'User'),
				h('option', { value: 'mod' }, 'Moderator'),
				h('option', { value: 'admin' }, 'Admin')
			);
			select.value = role;
			const apply = h('button', { class: 'btn small' }, 'Save');
			apply.addEventListener('click', async () => {
				apply.disabled = true;
				try {
					await api('/api/users/' + user.id + '/platform-role', { method: 'POST', body: { role: select.value } });
					toast('role updated, meow', 'ok');
					reload();
				} catch (err) {
					toast(err.message);
					apply.disabled = false;
				}
			});
			actions.append(select, apply);
		} else {
			actions.append(h('button', {
				class: 'btn small ghost',
				onclick: () => openProfile(user.id)
			}, 'Profile'));
		}
		const name = h('div', { class: 'directory-name' }, displayName(user));
		if (user.nameplate) name.style.color = user.nameplate;
		const row = h('div', { class: 'directory-row' },
			avatar(user, 32),
			h('div', { class: 'directory-info' },
				name,
				h('div', { class: 'directory-tag' },
					h('span', {}, '@' + user.username),
					role !== 'user' ? h('span', { class: 'role-badge platform-role platform-' + role }, platformRoleLabel(role)) : null
				)
			),
			actions
		);
		row.addEventListener('click', () => openProfile(user.id));
		return row;
	}

	function reportRow(rep, reload) {
		const when = new Date((rep.created_at || 0) * 1000).toLocaleString();
		const target = rep.target || { id: 0, username: 'unknown' };
		const reporter = rep.reporter || { id: 0, username: 'unknown' };
		const actionBtn = (label, cls, onClick) => h('button', {
			class: 'btn small ' + (cls || ''),
			onclick: onClick
		}, label);
		return h('div', { class: 'report-card' },
			h('div', { class: 'report-head' },
				avatar(reporter, 24, { status: false }),
				h('span', { class: 'report-reporter clickable', onclick: () => openProfile(reporter.id) }, displayName(reporter)),
				h('span', { class: 'report-arrow' }, '→'),
				avatar(target, 24, { status: false }),
				h('span', { class: 'report-target clickable', onclick: () => openProfile(target.id) }, displayName(target)),
				h('span', { class: 'report-time' }, when)
			),
			rep.message_preview ? h('div', { class: 'report-preview' }, rep.message_preview) : null,
			rep.reason ? h('div', { class: 'report-reason' }, rep.reason) : null,
			h('div', { class: 'report-actions' },
				actionBtn('View user', '', () => openProfile(target.id)),
				target.id === state.me.id ? null : actionBtn('Warn', '', () => openModerationModal(target, 'warn', reload)),
				target.id === state.me.id ? null : actionBtn('Suspend', '', () => openModerationModal(target, 'suspend', reload)),
				target.id !== state.me.id && canAdminPlatform() ? actionBtn('Ban', 'danger', () => openModerationModal(target, 'ban', reload)) : null,
				actionBtn('Dismiss', 'ghost', async () => {
					try {
						await api('/api/reports/' + rep.id + '/resolve', { method: 'POST', body: { status: 'dismissed' } });
						state.openReports = Math.max(0, state.openReports - 1);
						toast('Report dismissed', 'ok');
						reload();
					} catch (err) {
						toast(err.message);
					}
				})
			)
		);
	}

	function openModerationModal(target, action, onDone) {
		const isPunish = action === 'suspend' || action === 'ban';
		const titles = { warn: 'Warn user', suspend: 'Suspend user', ban: 'Ban user', lift: 'Lift punishment' };
		const reason = h('textarea', {
			class: 'input',
			rows: '3',
			maxlength: '300',
			placeholder: action === 'lift' ? 'optional note…' : 'why, meow?'
		});
		const duration = h('select', { class: 'input' },
			h('option', { value: '300' }, '5 minutes'),
			h('option', { value: '600' }, '10 minutes'),
			h('option', { value: '3600' }, '1 hour'),
			h('option', { value: '21600' }, '6 hours'),
			h('option', { value: '86400' }, '1 day'),
			h('option', { value: '259200' }, '3 days'),
			h('option', { value: '604800' }, '7 days'),
			h('option', { value: '2592000' }, '30 days'),
			h('option', { value: 'perm' }, 'Permanent')
		);
		duration.value = '86400';
		const body = h('div', {},
			isPunish ? h('div', { class: 'field' }, h('label', {}, 'Duration'), duration) : null,
			h('div', { class: 'field' }, h('label', {}, 'Reason'), reason)
		);
		const m = showModal({
			title: titles[action] || 'Moderate',
			subtitle: displayName(target),
			body,
			actions: [
				{ label: 'Cancel', onClick: () => m.close() },
				{
					label: action === 'lift' ? 'Lift' : action === 'warn' ? 'Warn' : action === 'suspend' ? 'Suspend' : 'Ban',
					class: action === 'warn' ? 'primary' : 'danger',
					onClick: async () => {
						try {
							const value = duration.value;
							await api(`/api/users/${target.id}/moderate`, {
								method: 'POST',
								body: {
									action,
									reason: reason.value.trim(),
									duration_seconds: isPunish && value !== 'perm' ? Number(value) : 0,
									permanent: isPunish && value === 'perm'
								}
							});
							toast('done, meow :3', 'ok');
							m.close();
							if (onDone) onDone();
						} catch (err) {
							toast(err.message);
						}
					}
				}
			]
		});
	}

	function openReportModal(opts) {
		const target = opts.target;
		if (!target) return;
		const reason = h('textarea', {
			class: 'input',
			rows: '4',
			maxlength: '500',
			placeholder: 'what happened? links and details help :3'
		});
		const m = showModal({
			title: 'Report',
			subtitle: opts.messageId ? `message from ${displayName(target)}` : displayName(target),
			body: h('div', { class: 'field' }, h('label', {}, 'Reason'), reason),
			actions: [
				{ label: 'Cancel', onClick: () => m.close() },
				{
					label: 'Send report', class: 'primary', onClick: async () => {
						try {
							await api('/api/reports', {
								method: 'POST',
								body: {
									target_user_id: target.id,
									message_id: opts.messageId || 0,
									reason: reason.value.trim()
								}
							});
							toast('report sent, thank you :3', 'ok');
							m.close();
						} catch (err) {
							toast(err.message);
						}
					}
				}
			]
		});
	}

	const searchTokens = new WeakMap();

	function renderAddFriend() {
		const input = h('input', {
			type: 'text',
			placeholder: 'Search by adachigit username…',
			autocomplete: 'off',
			value: state.friendQuery || ''
		});
		const results = h('div', { class: 'search-results' });
		let timer = null;
		const trigger = () => {
			clearTimeout(timer);
			runSearch(input.value, results);
		};
		input.addEventListener('input', () => {
			state.friendQuery = input.value;
			clearTimeout(timer);
			timer = setTimeout(trigger, 220);
		});
		const form = h('div', { class: 'search-box' },
			input,
			h('button', { class: 'btn primary', onclick: trigger }, icon('search'), 'Search')
		);
		const wrap = h('div', { class: 'add-friend' },
			h('h2', {}, 'Add Friend'),
			h('p', {}, 'Search for someone by their adachigit username. A request is sent instantly.'),
			form,
			results
		);
		if (state.friendQuery) setTimeout(trigger, 0);
		return wrap;
	}

	async function runSearch(query, container) {
		const token = (searchTokens.get(container) || 0) + 1;
		searchTokens.set(container, token);
		const current = () => searchTokens.get(container) === token;
		const q = String(query || '').trim();
		container.replaceChildren();
		if (!q) return;
		container.append(h('div', { class: 'sidebar-hint' }, 'Searching…'));
		try {
			const results = await api('/api/users/search?q=' + encodeURIComponent(q));
			if (!current()) return;
			container.replaceChildren();
			if (!results || results.length === 0) {
				container.append(h('div', { class: 'sidebar-hint' }, 'No users found.'));
				return;
			}
			for (const user of results) {
				const action = h('div');
				if (user.status === 'friend') {
					action.append(h('span', { class: 'status-label' }, 'Friend'));
				} else if (user.status === 'pending') {
					action.append(h('span', { class: 'status-label' }, 'Request sent'));
				} else if (user.status === 'incoming') {
					action.append(h('button', {
						class: 'btn small',
						onclick: () => { state.friendsTab = 'pending'; renderMain(); }
					}, 'Pending'));
				} else {
					action.append(h('button', {
						class: 'btn primary small',
						onclick: async (e) => {
							e.currentTarget.disabled = true;
							try {
								const res = await api('/api/friends/request', {
									method: 'POST',
									body: { username: user.username }
								});
								toast(res.status === 'accepted' ? 'Friend added' : 'Request sent', 'ok');
								await refreshBootstrap();
								runSearch(q, container);
							} catch (err) {
								toast(err.message);
								e.currentTarget.disabled = false;
							}
						}
					}, 'Add Friend'));
				}
				const sname = h('div', { class: 'name' }, displayName(user));
				if (user.nameplate) sname.style.color = user.nameplate;
				container.append(h('div', { class: 'search-result' },
					avatar(user, 34),
					h('div', { class: 'info' },
						sname,
						h('div', { class: 'tag' }, '@' + user.username)
					),
					action
				));
			}
		} catch (err) {
			if (!current()) return;
			container.replaceChildren();
			toast(err.message || 'search failed');
		}
	}

	async function openDMWith(friend) {
		if (!friend) return;
		let dm = state.dms.find(d => d.conversation_id === friend.dm_conversation_id);
		if (friend.dm_conversation_id && dm) {
			openConversation({ kind: 'dm', conversationId: dm.conversation_id, user: dm.user, name: dm.user.username });
			return;
		}
		try {
			const res = await api('/api/dm/' + friend.id, { method: 'POST' });
			await refreshBootstrap();
			dm = state.dms.find(d => d.conversation_id === res.conversation_id);
			if (dm) openConversation({ kind: 'dm', conversationId: dm.conversation_id, user: dm.user, name: dm.user.username });
		} catch (err) {
			toast(err.message);
		}
	}



	function openServer(server) {
		const textChannels = server.channels.filter(c => c.kind !== 'voice');
		const ch = textChannels.find(c => c.name === 'general') || textChannels[0] || server.channels[0];
		if (!ch) {
			toast('This server has no channels yet');
			return;
		}
		state.memberSearch = '';
		if (ch.kind === 'voice') {
			openVoiceChannel(ch, server);
			return;
		}
		openConversation({
			kind: 'channel',
			conversationId: ch.conversation_id,
			name: ch.name,
			topic: ch.topic,
			serverId: server.id,
			serverName: server.name
		});
	}

	function goHome() {
		state.active = null;
		state.messages = [];
		state.messageIds.clear();
		state.draft = '';
		if (location.hash !== '#/friends') history.pushState(null, '', '#/friends');
		renderApp();
	}



	function renderMembers() {
		const el = document.getElementById('members');
		if (!el) return;
		el.replaceChildren();
		el.classList.remove('hidden');
		document.querySelector('.app')?.classList.remove('no-members');
		if (!state.active) {
			renderActiveNow(el);
			return;
		}
		if (state.active.kind === 'dm') {
			renderDMProfile(el);
			return;
		}
		renderServerMembers(el);
	}

	function renderActiveNow(el) {
		el.append(h('div', { class: 'right-panel-header' },
			h('span', {}, 'Active Now'),
			h('button', { class: 'right-panel-icon', title: 'Help', onclick: () => toast('active now is mostly visual for now :3') }, icon('help'))
		));
		const online = state.friends.filter(f => isOnline(f.id));
		if (online.length === 0) {
			el.append(h('div', { class: 'active-empty' },
				h('div', { class: 'active-empty-title' }, 'It’s quiet right now'),
				h('p', {}, 'When your friends come online, they’ll show up here :3')
			));
			return;
		}
		const list = h('div', { class: 'active-now-list' });
		for (const f of online.slice(0, 10)) {
			const activeName = h('div', { class: 'active-card-name' }, displayName(f));
			if (f.nameplate) activeName.style.color = f.nameplate;
			const card = h('div', { class: 'active-card clickable' },
				avatar(f, 40),
				h('div', { class: 'active-card-info' },
					activeName,
					h('div', { class: 'active-card-sub' }, statusLabel(statusFor(f.id)))
				),
				h('button', {
					class: 'active-card-message',
					title: 'Message',
					onclick: e => { e.stopPropagation(); openDMWith(f); }
				}, icon('chat'))
			);
			card.addEventListener('click', () => openProfile(f.id));
			list.append(card);
		}
		el.append(list);
	}

	function renderDMProfile(el) {
		const user = state.active.user;
		const cacheKey = 'user:' + user.id;
		if (!state.profileCache.has(cacheKey) && !state.profileLoading.has(cacheKey)) {
			state.profileLoading.add(cacheKey);
			api('/api/users/' + user.id)
				.then(p => state.profileCache.set(cacheKey, p))
				.catch(() => state.profileCache.set(cacheKey, null))
				.finally(() => {
					state.profileLoading.delete(cacheKey);
					if (state.active?.kind === 'dm' && state.active.user.id === user.id) renderMembers();
				});
		}
		const p = state.profileCache.get(cacheKey) || user;
		const status = statusFor(user.id);
		const name = h('div', { class: 'dm-profile-name' }, displayName(p));
		if (p.nameplate) name.style.color = p.nameplate;
		const badgeRow = h('div', { class: 'dm-profile-badges' });
		const mobileBadge = h('span', {
			class: 'dm-badge dm-mobile-badge' + (state.mobile.has(user.id) ? '' : ' hidden'),
			title: 'On mobile',
			dataset: { userMobile: String(user.id) }
		}, icon('phone'));
		badgeRow.append(mobileBadge);
		const roles = [];
		if (p.custom_role) {
			roles.push(h('span', {
				class: 'role-badge',
				style: `color:${p.custom_role.color};border-color:${p.custom_role.color}55;background:${p.custom_role.color}14`
			}, p.custom_role.name));
		}
		if (p.server_role) {
			roles.push(h('span', { class: 'role-badge system-role' },
				p.server_role === 'owner' ? 'Owner' : p.server_role === 'admin' ? 'Admin' : p.server_role === 'mod' ? 'Moderator' : 'Member'));
		}
		const card = h('div', { class: 'dm-profile-card' },
			h('div', { class: 'dm-profile-banner', style: profileBannerStyle(p, state.mySettings) }),
			h('div', { class: 'dm-profile-body' },
				h('div', { class: 'dm-profile-avatar' }, avatar(p, 80)),
				name,
				h('div', { class: 'dm-profile-handle-row' },
					h('span', { class: 'dm-profile-handle' }, '@' + p.username),
					p.pronouns ? h('span', { class: 'pronouns-pill small' }, p.pronouns) : null
				),
				h('div', { class: 'dm-profile-status' },
					h('span', { class: statusDotClass(status) }),
					h('span', {}, statusLabel(status)),
					h('span', { class: 'dm-profile-dot' }, '•'),
					h('span', {}, state.mobile.has(user.id) ? 'Mobile' : 'Desktop')
				),
				badgeRow,
				h('div', { class: 'dm-profile-divider' }),
				h('div', { class: 'dm-profile-section' },
					h('div', { class: 'dm-profile-section-title' }, 'About Me'),
					h('p', {}, p.bio || 'This user hasn’t written a bio yet.')
				),
				roles.length ? h('div', { class: 'dm-profile-section' },
					h('div', { class: 'dm-profile-section-title' }, 'Roles'),
					h('div', { class: 'profile-roles' }, ...roles)
				) : null
			),
			h('div', { class: 'dm-profile-footer' },
				h('button', { class: 'btn primary full', onclick: () => openProfile(user.id) }, 'View Full Profile')
			)
		);
		el.append(card);
	}

	function renderServerMembers(el) {
		const srv = activeServer();
		if (!srv) return;
		const search = h('input', {
			type: 'text',
			placeholder: `Search ${srv.name}`,
			autocomplete: 'off',
			value: state.memberSearch || ''
		});
		const applyFilter = () => {
			const q = search.value.trim().toLowerCase();
			state.memberSearch = search.value;
			el.querySelectorAll('.member-group').forEach(group => {
				let visible = 0;
				group.querySelectorAll('.member-row').forEach(row => {
					const show = !q || (row.dataset.search || '').includes(q);
					row.classList.toggle('hidden', !show);
					if (show) visible++;
				});
				group.classList.toggle('hidden', visible === 0);
			});
		};
		search.addEventListener('input', applyFilter);
		el.append(h('div', { class: 'right-panel-header member-panel-header' },
			h('div', { class: 'member-search' }, icon('search'), search)
		));
		const online = srv.members.filter(m => isOnline(m.id));
		const offline = srv.members.filter(m => !isOnline(m.id));
		const groups = new Map();
		for (const m of online) {
			const label = m.role_name || (m.role === 'owner' ? 'Owner' : m.role === 'admin' ? 'Admin' : m.role === 'mod' ? 'Moderator' : 'Online');
			const color = m.role_color || (m.role === 'owner' ? '#60a5fa' : m.role === 'admin' ? '#c4b5fd' : m.role === 'mod' ? '#fbbf24' : '#949ba4');
			if (!groups.has(label)) groups.set(label, { label, color, members: [] });
			groups.get(label).members.push(m);
		}
		el.append(h('div', { class: 'members-title' }, `Online — ${online.length}`));
		const sysOrder = new Map([['Owner', 0], ['Admin', 1], ['Moderator', 2]]);
		const roleOrder = new Map((srv.roles || []).map((role, index) => [role.name, index]));
		const sortedGroups = [...groups.values()].sort((a, b) => {
			const rank = group => {
				if (sysOrder.has(group.label)) return sysOrder.get(group.label);
				if (group.label === 'Online') return 10000;
				return 100 + (roleOrder.get(group.label) ?? 1000);
			};
			return rank(a) - rank(b);
		});
		for (const group of sortedGroups) {
			const groupEl = h('div', { class: 'member-group' },
				h('div', { class: 'member-group-title' },
					h('span', { class: 'member-group-dot', style: `background:${group.color}` }),
					h('span', {}, `${group.label} — ${group.members.length}`)
				),
				...group.members.map(m => memberRow(m, srv))
			);
			el.append(groupEl);
		}
		if (offline.length) {
			const offlineGroup = h('div', { class: 'member-group member-group-offline' },
				h('div', { class: 'member-group-title' }, `Offline — ${offline.length}`),
				...offline.map(m => memberRow(m, srv))
			);
			el.append(offlineGroup);
		}
		applyFilter();
	}

	function memberRow(m, srv) {
		const online = isOnline(m.id);
		const sysColor = m.role === 'owner' ? '#60a5fa' : m.role === 'admin' ? '#c4b5fd' : m.role === 'mod' ? '#fbbf24' : '';
		const roleColor = m.role_color || sysColor;
		const name = h('span', { class: 'name' }, displayName(m));
		const c = nameColor(m, roleColor);
		if (c) name.style.color = c;
		const mobile = h('span', {
			class: 'member-mobile' + (state.mobile.has(m.id) ? '' : ' hidden'),
			title: 'On mobile',
			dataset: { userMobile: String(m.id) }
		}, icon('phone'));
		const row = h('div', {
			class: 'member-row clickable' + (online ? '' : ' offline'),
			dataset: { search: `${displayName(m)} ${m.username}`.toLowerCase() }
		},
			avatar(m, 32),
			h('div', { class: 'member-copy' },
				h('div', { class: 'member-name-line' }, name, mobile),
				h('div', { class: 'member-sub' }, online ? statusLabel(statusFor(m.id)) : 'Offline')
			)
		);
		row.addEventListener('click', () => openProfile(m.id, srv.id));
		return row;
	}



	function showModal({ title, subtitle, body, actions }) {
		const overlay = h('div', { class: 'modal-overlay' });
		const card = h('div', { class: 'modal' },
			h('h2', {}, title),
			subtitle ? h('p', { class: 'modal-sub' }, subtitle) : null,
			body,
			h('div', { class: 'modal-actions' }, ...(actions || []).map(a =>
				h('button', {
					class: 'btn ' + (a.class || 'ghost'),
					onclick: a.onClick
				}, a.label)
			))
		);
		overlay.append(card);
		const close = () => overlay.remove();
		overlay.addEventListener('click', e => { if (e.target === overlay) close(); });
		const onKey = e => { if (e.key === 'Escape') { close(); document.removeEventListener('keydown', onKey); } };
		document.addEventListener('keydown', onKey);
		document.body.append(overlay);
		return { close, card };
	}

	function showCard(card) {
		const overlay = h('div', { class: 'modal-overlay' });
		overlay.append(card);
		const close = () => overlay.remove();
		overlay.addEventListener('click', e => { if (e.target === overlay) close(); });
		const onKey = e => { if (e.key === 'Escape') { close(); document.removeEventListener('keydown', onKey); } };
		document.addEventListener('keydown', onKey);
		document.body.append(overlay);
		return { close };
	}

	async function openProfile(userID, serverID) {
		if (!userID) return;
		try {
			const q = serverID ? `?server_id=${serverID}` : '';
			const p = await api(`/api/users/${userID}${q}`);
			const status = statusFor(p.id);
			const roles = [];
			if (p.custom_role) {
				roles.push(h('span', {
					class: 'role-badge',
					style: `color:${p.custom_role.color};border-color:${p.custom_role.color}55;background:${p.custom_role.color}14`
				}, p.custom_role.name));
			}
			if (p.server_role) {
				roles.push(h('span', { class: 'role-badge system-role' },
					p.server_role === 'owner' ? 'Owner' : p.server_role === 'admin' ? 'Admin' : p.server_role === 'mod' ? 'Moderator' : 'Member'));
			}
			const targetPlatformRole = p.platform_role || 'user';
			if (targetPlatformRole !== 'user') {
				roles.push(h('span', { class: 'role-badge platform-role platform-' + targetPlatformRole },
					platformRoleLabel(targetPlatformRole)));
			}
			const mobileBadge = state.mobile.has(p.id)
				? h('span', { class: 'profile-mobile-badge', title: 'On mobile' }, icon('phone'))
				: null;
			const profileName = h('h2', { class: 'profile-name', dataset: { profileName: String(p.id) } }, displayName(p));
			if (p.nameplate) profileName.style.color = p.nameplate;
			const actions = h('div', { class: 'profile-actions' });
			const closeBtn = h('button', {
				class: 'profile-close icon-btn',
				title: 'Close',
				onclick: () => close()
			}, icon('x'));
			const card = h('div', { class: 'modal profile-modal dc-profile-modal' },
				h('div', { class: 'profile-hero' },
					h('div', {
						class: 'profile-banner',
						style: profileBannerStyle(p, state.mySettings),
						dataset: { profileBanner: String(p.id) }
					}),
					closeBtn,
					h('div', { class: 'profile-avatar-wrap', dataset: { profileAvatar: String(p.id) } }, avatar(p, 88))
				),
				h('div', { class: 'profile-body' },
					h('div', { class: 'profile-name-row' }, profileName, mobileBadge),
					h('div', { class: 'profile-meta-row' },
						h('span', { class: 'profile-tag' }, '@' + p.username),
						h('span', {
							class: 'pronouns-pill' + (p.pronouns ? '' : ' hidden'),
							dataset: { profilePronouns: String(p.id) }
						}, p.pronouns || '')
					),
					h('div', { class: 'profile-status' },
						h('span', { class: statusDotClass(status) }),
						statusLabel(status)
					),
					roles.length ? h('div', { class: 'profile-roles' }, ...roles) : null,
					actions,
					(() => {
						if (p.id === state.me.id || !canModeratePlatform()) return null;
						if (platformRank(targetPlatformRole) >= platformRank(state.myPlatformRole)) return null;
						const reopen = () => { close(); openProfile(userID, serverID); };
						const restricted = moderationActive(p.moderation);
						const controls = h('div', { class: 'moderation-actions' },
							h('button', { class: 'btn small', onclick: () => openModerationModal(p, 'warn', reopen) }, 'Warn'),
							h('button', { class: 'btn small', onclick: () => openModerationModal(p, 'suspend', reopen) }, 'Suspend'),
							canAdminPlatform() ? h('button', { class: 'btn small danger', onclick: () => openModerationModal(p, 'ban', reopen) }, 'Ban') : null,
							restricted ? h('button', { class: 'btn small ghost', onclick: () => openModerationModal(p, 'lift', reopen) }, 'Lift') : null
						);
						if (isPlatformOwner()) {
							const roleSelect = h('select', { class: 'input small-select' },
								h('option', { value: 'user' }, 'User'),
								h('option', { value: 'mod' }, 'Moderator'),
								h('option', { value: 'admin' }, 'Admin')
							);
							roleSelect.value = targetPlatformRole;
							controls.append(h('div', { class: 'platform-role-row' },
								roleSelect,
								h('button', {
									class: 'btn small',
									onclick: async () => {
										try {
											await api(`/api/users/${p.id}/platform-role`, { method: 'POST', body: { role: roleSelect.value } });
											toast('role updated, meow', 'ok');
											reopen();
										} catch (err) {
											toast(err.message);
										}
									}
								}, 'Apply role')
							));
						}
						const historyBox = h('div', { class: 'moderation-history' });
						api(`/api/users/${p.id}/moderation`).then(list => {
							if (!list || !list.length) return;
							historyBox.append(h('div', { class: 'moderation-history-title' }, 'Recent actions'));
							for (const entry of list.slice(0, 5)) {
								historyBox.append(h('div', { class: 'moderation-history-row' },
									h('span', { class: 'moderation-history-action' }, entry.action),
									h('span', { class: 'moderation-history-reason' }, entry.reason || ''),
									h('span', { class: 'moderation-history-meta' },
										(entry.moderator?.username || '?') + ' · ' + new Date(entry.created_at * 1000).toLocaleDateString())
								));
							}
						}).catch(() => {});
						return h('div', { class: 'profile-section moderation-section' },
							h('div', { class: 'profile-section-title' }, 'Moderation'),
							restricted ? h('div', { class: 'moderation-status' },
								h('span', { class: 'moderation-kind' }, restrictionLabel(p.moderation)),
								p.moderation.reason ? h('span', { class: 'moderation-reason' }, p.moderation.reason) : null
							) : null,
							controls,
							historyBox
						);
					})(),
					h('div', { class: 'profile-section' },
						h('div', { class: 'profile-section-title' }, 'About Me'),
						h('div', { class: 'profile-bio' }, p.bio || 'This user hasn’t written a bio yet.')
					),
					p.auth_source === 'local' ? null : h('div', { class: 'profile-section' },
						h('div', { class: 'profile-section-title' }, 'Connections'),
						h('a', {
							class: 'profile-connection',
							href: 'https://git.adachip.dev/' + encodeURIComponent(p.username),
							target: '_blank',
							rel: 'noreferrer'
						}, icon('users'), h('span', {}, 'adachigit'), h('span', { class: 'profile-connection-handle' }, '@' + p.username))
					)
				)
			);
			const { close } = showCard(card);
			actions.append(
				h('button', {
					class: 'btn',
					title: 'Copy your user ID',
					onclick: () => { copyText(String(p.id)); toast('User ID copied', 'ok'); }
				}, 'Copy User ID'),
				h('button', {
					class: 'btn',
					title: 'Copy a link to this profile',
					onclick: () => {
						copyText(`${location.origin}/#/user/${p.id}`);
						toast('Profile link copied', 'ok');
					}
				}, 'Share Profile'),
				p.id === state.me.id ? null : h('button', {
					class: 'btn',
					onclick: () => openReportModal({ target: p })
				}, 'Report User')
			);
			if (p.id === state.me.id) {
				actions.prepend(h('button', {
					class: 'btn primary',
					onclick: () => { close(); openEditProfile(); }
				}, 'Edit Profile'));
			} else {
				const friend = state.friends.find(f => f.id === p.id);
				if (friend) {
					actions.append(h('button', {
						class: 'btn primary',
						onclick: () => { close(); openDMWith(friend); }
					}, 'Message'));
				} else {
					actions.append(h('button', {
						class: 'btn primary',
						onclick: async (e) => {
							e.currentTarget.disabled = true;
							try {
								const res = await api('/api/friends/request', { method: 'POST', body: { username: p.username } });
								toast(res.status === 'accepted' ? 'Friend added' : 'Request sent', 'ok');
								close();
								await refreshBootstrap();
							} catch (err) {
								toast(err.message);
								e.currentTarget.disabled = false;
							}
						}
					}, 'Add Friend'));
				}
			}
		} catch (err) {
			toast(err.message || 'could not load profile');
		}
	}

	function openEditProfile() {
		openUserSettings('profile');
	}

	function profileBannerStyle(profile, settings) {
		if (profile && profile.banner_url) {
			return `background-image:url(${withMediaVersion(profile.banner_url, profile.id)});background-size:cover;background-position:center`;
		}
		const a = (profile && profile.theme_a) || settings.theme_a || '#2563eb';
		const b = (profile && profile.theme_b) || settings.theme_b || '#0b1220';
		return `background:linear-gradient(135deg, ${a}, ${b} 95%)`;
	}

	async function openUserSettings(initialTab = 'profile') {
		try {
			let profile = await api('/api/users/' + state.me.id);
			const settings = { ...state.mySettings };
			let tab = ['profile', 'appearance', 'chats', 'account'].includes(initialTab) ? initialTab : 'profile';
			const tabs = [
				['profile', 'Profile'],
				['appearance', 'Appearance'],
				['chats', 'Chats'],
				['account', 'Account']
			];
			const navList = h('div', { class: 'settings-nav-list' });
			const content = h('div', { class: 'settings-content' });
			const overlay = h('div', { class: 'settings-overlay' });
			const closeBtn = h('button', {
				class: 'settings-close icon-btn',
				title: 'Close',
				onclick: () => close()
			}, icon('x'));
			const screen = h('div', { class: 'settings-screen' },
				h('div', { class: 'settings-nav' },
					h('div', { class: 'settings-user-mini' },
						avatar(state.me, 32, { status: false }),
						h('div', { class: 'settings-user-mini-copy' },
							h('div', { class: 'settings-user-mini-name' }, displayName(state.me)),
							h('div', { class: 'settings-user-mini-sub' }, 'Edit Profile')
						)
					),
					h('div', { class: 'settings-nav-label' }, 'User Settings'),
					navList,
					h('div', { class: 'settings-nav-spacer' }),
					h('button', {
						class: 'settings-logout',
						onclick: () => { window.location.href = '/auth/logout'; }
					}, icon('logout'), h('span', {}, 'Log Out'))
				),
				content,
				closeBtn
			);
			overlay.append(screen);
			document.body.append(overlay);
			const close = () => {
				overlay.remove();
				document.removeEventListener('keydown', onKey);
			};
			const onKey = e => { if (e.key === 'Escape') close(); };
			document.addEventListener('keydown', onKey);

			const paint = () => {
				navList.replaceChildren(...tabs.map(([id, label]) =>
					h('button', {
						class: 'settings-nav-item' + (tab === id ? ' active' : ''),
						onclick: () => { tab = id; paint(); }
					}, label)
				));
				content.replaceChildren();
				content.append(h('div', { class: 'settings-content-header' },
					h('h1', {}, tabs.find(t => t[0] === tab)?.[1] || 'User Settings')
				));
				if (tab === 'profile') content.append(profileTab());
				else if (tab === 'appearance') content.append(appearanceTab());
				else if (tab === 'account') content.append(accountTab());
				else content.append(chatsTab());
			};

			const refreshProfile = async () => {
				profile = await api('/api/users/' + state.me.id);
				state.me.avatar_url = profile.avatar_url;
				for (const msg of state.messages) {
					if (msg.sender.id === state.me.id) msg.sender.avatar_url = profile.avatar_url;
				}
			};

			const profileTab = () => {
				const pfpPreview = h('div', { class: 'settings-avatar-preview' }, avatar(profile, 64, { status: false }));
				const pfpInput = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif', class: 'settings-file-input' });
				const pfpChoose = h('label', { class: 'btn small upload-btn' }, 'Choose file', pfpInput);
				const pfpUpload = h('button', { class: 'btn small' }, 'Upload PFP');
				const pfpRemove = h('button', { class: 'btn ghost small' }, 'Remove');
				pfpUpload.addEventListener('click', async () => {
					if (!pfpInput.files || !pfpInput.files[0]) { toast('Choose an image first'); return; }
					pfpUpload.disabled = true;
					try {
						const fd = new FormData();
						fd.append('avatar', pfpInput.files[0]);
						await api('/api/me/avatar', { method: 'POST', body: fd });
						await refreshProfile();
						pfpPreview.replaceChildren(avatar(profile, 64, { status: false }));
						renderSidebar();
						if (state.active) renderMessages();
						toast('Profile picture updated', 'ok');
					} catch (err) {
						toast(err.message);
					} finally {
						pfpUpload.disabled = false;
					}
				});
				pfpRemove.addEventListener('click', async () => {
					try {
						await api('/api/me/avatar', { method: 'DELETE' });
						await refreshProfile();
						pfpPreview.replaceChildren(avatar(profile, 64, { status: false }));
						renderSidebar();
						if (state.active) renderMessages();
						toast('Profile picture removed', 'ok');
					} catch (err) {
						toast(err.message);
					}
				});

				const bannerPreview = h('div', { class: 'settings-banner-preview', style: profileBannerStyle(profile, settings) });
				const bannerInput = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif', class: 'settings-file-input' });
				const bannerChoose = h('label', { class: 'btn small upload-btn' }, 'Choose file', bannerInput);
				const bannerUpload = h('button', { class: 'btn small' }, 'Upload banner GIF');
				const bannerRemove = h('button', { class: 'btn ghost small' }, 'Remove');
				bannerUpload.addEventListener('click', async () => {
					if (!bannerInput.files || !bannerInput.files[0]) { toast('Choose an image first'); return; }
					bannerUpload.disabled = true;
					try {
						const fd = new FormData();
						fd.append('banner', bannerInput.files[0]);
						await api('/api/me/banner', { method: 'POST', body: fd });
						await refreshProfile();
						bannerPreview.style.cssText = profileBannerStyle(profile, settings);
						toast('Profile banner updated', 'ok');
					} catch (err) {
						toast(err.message);
					} finally {
						bannerUpload.disabled = false;
					}
				});
				bannerRemove.addEventListener('click', async () => {
					try {
						await api('/api/me/banner', { method: 'DELETE' });
						await refreshProfile();
						bannerPreview.style.cssText = profileBannerStyle(profile, settings);
						toast('Profile banner removed', 'ok');
					} catch (err) {
						toast(err.message);
					}
				});

				const display = h('input', { class: 'input', maxlength: '50', value: profile.display_name || profile.username });
				const bio = h('textarea', { class: 'input', maxlength: '190', rows: '4', placeholder: 'Tell people about yourself…' });
				bio.value = profile.bio || '';
				const pronouns = h('input', { class: 'input', maxlength: '40', placeholder: 'she/her, he/him, they/them…', value: profile.pronouns || '' });
				const nameplate = h('input', { class: 'input', maxlength: '7', placeholder: '#60a5fa or blank', value: settings.nameplate || '' });
				const status = h('select', { class: 'input' },
					h('option', { value: 'online' }, 'Online'),
					h('option', { value: 'idle' }, 'Idle'),
					h('option', { value: 'dnd' }, 'Do Not Disturb'),
					h('option', { value: 'offline' }, 'Offline')
				);
				status.value = state.myStatus || profile.status || 'online';
				const save = h('button', { class: 'btn primary' }, 'Save profile');
				save.addEventListener('click', async () => {
					save.disabled = true;
					try {
						const res = await api('/api/me', {
							method: 'PATCH',
							body: { display_name: display.value.trim(), bio: bio.value, status: status.value, nameplate: nameplate.value.trim(), pronouns: pronouns.value.trim() }
						});
						profile = res;
						state.myStatus = res.status;
						state.mySettings.nameplate = res.nameplate || '';
						state.me.nameplate = res.nameplate || '';
						state.me.display_name = res.display_name || res.username;
						for (const msg of state.messages) {
							if (msg.sender.id === state.me.id) {
								msg.sender.nameplate = res.nameplate || '';
								msg.sender.display_name = res.display_name || res.username;
							}
						}
						toast('Profile updated', 'ok');
						renderSidebar();
						updatePresenceDom();
						renderMessages();
					} catch (err) {
						toast(err.message);
					} finally {
						save.disabled = false;
					}
				});

				return h('div', { class: 'settings-form' },
					h('div', { class: 'settings-field' },
						h('label', {}, 'Profile picture'),
						h('div', { class: 'settings-avatar-row' }, pfpPreview, h('div', { class: 'settings-upload-actions' }, pfpChoose, h('div', { class: 'settings-inline' }, pfpUpload, pfpRemove)))
					),
					h('div', { class: 'settings-field' },
						h('label', {}, 'Profile banner GIF'),
						bannerPreview,
						h('div', { class: 'settings-upload-actions' }, bannerChoose, h('div', { class: 'settings-inline' }, bannerUpload, bannerRemove))
					),
					h('div', { class: 'settings-field' }, h('label', {}, 'Display name (syncs to Forgejo)'), display),
					h('div', { class: 'settings-field' }, h('label', {}, 'Pronouns'), pronouns),
					h('div', { class: 'settings-field' }, h('label', {}, 'Bio'), bio),
					h('div', { class: 'settings-field' }, h('label', {}, 'Nameplate color'), nameplate),
					h('div', { class: 'settings-field' }, h('label', {}, 'Status'), status),
					h('div', { class: 'settings-actions' }, save)
				);
			};

			const appearanceTab = () => {
				const size = h('select', { class: 'input' },
					h('option', { value: '12' }, 'Small'),
					h('option', { value: '14' }, 'Medium'),
					h('option', { value: '16' }, 'Large'),
					h('option', { value: '18' }, 'Extra large')
				);
				size.value = String(settings.text_size || 14);
				const themeA = h('input', { type: 'color', class: 'color-input', value: settings.theme_a || '#2563eb' });
				const themeB = h('input', { type: 'color', class: 'color-input', value: settings.theme_b || '#0b1220' });
				const previewName = h('div', { class: 'settings-preview-name' }, displayName(state.me));
				if (settings.nameplate) previewName.style.color = settings.nameplate;
				const previewText = h('div', { class: 'settings-preview-text' }, 'The quick brown fox jumps over the lazy dog.');
				const preview = h('div', { class: 'settings-profile-preview' },
					h('div', { class: 'settings-preview-body' },
						avatar(state.me, 54, { status: false }),
						previewName,
						h('div', { class: 'settings-preview-tag' }, '@' + state.me.username)
					),
					h('div', { class: 'settings-preview-message' }, previewText)
				);
				const updatePreview = () => {
					preview.style.cssText = `background:linear-gradient(180deg, rgba(5,8,13,.10), rgba(5,8,13,.58)), linear-gradient(135deg, ${themeA.value}, ${themeB.value} 95%)`;
					previewText.style.fontSize = size.value + 'px';
				};
				themeA.addEventListener('input', updatePreview);
				themeB.addEventListener('input', updatePreview);
				size.addEventListener('change', updatePreview);
				const presets = [
					['Ocean', '#2563eb', '#0b1220'],
					['Violet', '#7c3aed', '#111827'],
					['Sunset', '#f97316', '#1e1b4b'],
					['Mint', '#10b981', '#052e2b'],
					['Candy', '#ec4899', '#1e1b4b'],
					['Ash', '#64748b', '#0b1220']
				];
				const presetRow = h('div', { class: 'gradient-presets' },
					...presets.map(([name, a, b]) => {
						const sw = h('button', {
							class: 'gradient-swatch',
							title: name,
							style: `background:linear-gradient(135deg, ${a}, ${b})`
						});
						sw.addEventListener('click', () => {
							themeA.value = a;
							themeB.value = b;
							updatePreview();
						});
						return sw;
					})
				);
				const save = h('button', { class: 'btn primary' }, 'Save appearance');
				save.addEventListener('click', async () => {
					save.disabled = true;
					try {
						const res = await api('/api/me', {
							method: 'PATCH',
							body: { text_size: Number(size.value), theme_a: themeA.value, theme_b: themeB.value }
						});
						settings.text_size = Number(size.value);
						settings.theme_a = themeA.value;
						settings.theme_b = themeB.value;
						state.mySettings.text_size = settings.text_size;
						state.mySettings.theme_a = settings.theme_a;
						state.mySettings.theme_b = settings.theme_b;
						if (res.theme_a) state.mySettings.theme_a = res.theme_a;
						if (res.theme_b) state.mySettings.theme_b = res.theme_b;
						applyUserSettings();
						toast('Appearance saved', 'ok');
					} catch (err) {
						toast(err.message);
					} finally {
						save.disabled = false;
					}
				});
				updatePreview();
				return h('div', { class: 'settings-form' },
					h('div', { class: 'settings-field' }, h('label', {}, 'Text size'), size),
					h('div', { class: 'settings-field' }, h('label', {}, 'Gradient theme presets'), presetRow),
					h('div', { class: 'settings-field' },
						h('label', {}, 'Custom gradient'),
						h('div', { class: 'settings-inline' }, themeA, themeB)
					),
					preview,
					h('div', { class: 'settings-actions' }, save)
				);
			};

			const chatsTab = () => {
				let auto = !!settings.auto_purge;
				const toggle = h('button', {
					class: 'toggle' + (auto ? ' on' : ''),
					type: 'button',
					role: 'switch',
					'aria-checked': String(auto)
				}, h('span', { class: 'toggle-knob' }));
				toggle.addEventListener('click', () => {
					auto = !auto;
					toggle.classList.toggle('on', auto);
					toggle.setAttribute('aria-checked', String(auto));
				});
				const save = h('button', { class: 'btn primary' }, 'Save chat settings');
				save.addEventListener('click', async () => {
					save.disabled = true;
					try {
						await api('/api/me', { method: 'PATCH', body: { auto_purge: auto } });
						settings.auto_purge = auto;
						state.mySettings.auto_purge = auto;
						toast('Chat settings saved', 'ok');
					} catch (err) {
						toast(err.message);
					} finally {
						save.disabled = false;
					}
				});
				return h('div', { class: 'settings-form' },
					h('div', { class: 'toggle-row' },
						toggle,
						h('div', { class: 'toggle-copy' },
							h('div', { class: 'toggle-title' }, 'Toggle auto purge messages after 4 weeks'),
							h('div', { class: 'toggle-desc' }, 'this helps me keep the platform more maintainable and usable. if you want to help me continue this work, you can toggle it on.')
						)
					),
					h('div', { class: 'hint' }, 'Only your own messages are purged. Pinned messages are kept. This is off by default.'),
					h('div', { class: 'settings-actions' }, save)
				);
			};

			const accountTab = () => {
				return h('div', { class: 'settings-form' },
					h('div', { class: 'settings-section' },
						h('div', { class: 'settings-title' }, 'Account Info'),
						h('div', { class: 'account-row' },
							h('span', {}, 'Username'),
							h('span', { class: 'account-value' }, '@' + profile.username)
						),
						h('div', { class: 'account-row' },
							h('span', {}, 'Display name'),
							h('span', { class: 'account-value' }, displayName(profile))
						),
						h('div', { class: 'account-row' },
							h('span', {}, 'Account type'),
							profile.auth_source === 'local'
								? h('span', { class: 'account-value' }, 'local account')
								: h('a', {
									class: 'account-value account-link',
									href: 'https://git.adachip.dev/' + encodeURIComponent(profile.username),
									target: '_blank',
									rel: 'noreferrer'
								}, 'adachigit')
						)
					),
					h('div', { class: 'settings-section' },
						h('div', { class: 'settings-title' }, 'Session'),
						h('p', { class: 'settings-copy' }, 'Logging out will send you back to the login screen.'),
						h('div', { class: 'settings-actions' },
							h('button', {
								class: 'btn danger',
								onclick: () => { window.location.href = '/auth/logout'; }
							}, 'Log Out')
						)
					)
				);
			};

			paint();
		} catch (err) {
			toast(err.message || 'could not load settings');
		}
	}

	function openStatusMenu() {
		const options = [
			['online', 'Online', '#22c55e'],
			['idle', 'Idle', '#eab308'],
			['dnd', 'Do Not Disturb', '#ef4444'],
			['offline', 'Offline', '#8d99ad']
		];
		const body = h('div', { class: 'status-options' });
		const m = showModal({
			title: 'Set Status',
			subtitle: 'How you appear to everyone else.',
			body,
			actions: [{ label: 'Cancel', onClick: () => m.close() }]
		});
		for (const [value, label, color] of options) {
			const row = h('button', { class: 'status-option' + (state.myStatus === value ? ' active' : '') },
				h('span', { class: 'status-dot status-' + value }),
				h('span', { class: 'status-option-label' }, label),
				state.myStatus === value ? icon('check') : null
			);
			row.addEventListener('click', async () => {
				try {
					const res = await api('/api/me', { method: 'PATCH', body: { status: value } });
					state.myStatus = res.status;
					toast('Status set to ' + label, 'ok');
					m.close();
					renderSidebar();
					updatePresenceDom();
				} catch (err) {
					toast(err.message);
				}
			});
			body.append(row);
		}
	}

	function closeContextMenus() {
		document.querySelectorAll('.context-menu').forEach(el => el.remove());
	}

	function openMessageMenu(e, msg) {
		closeContextMenus();
		const own = msg.sender.id === state.me.id;
		const srv = activeServer();
		const canModerate = state.active?.kind === 'channel' && srv && (srv.role === 'owner' || srv.role === 'admin' || srv.role === 'mod');
		const canPin = canModerate || state.active?.kind === 'dm';
		const items = [];
		items.push({ label: 'Reply', icon: 'reply', onClick: () => startReply(msg) });
		items.push({ label: 'Add Reaction', icon: 'smile', onClick: () => openReactionPicker(null, msg) });
		if (own) items.push({ label: 'Edit Message', icon: 'edit', onClick: () => openEditMessage(msg) });
		if (own || canModerate) items.push({ label: 'Delete Message', icon: 'trash', danger: true, onClick: () => confirmDeleteMessage(msg) });
		if (canPin) items.push({ label: msg.pinned ? 'Unpin Message' : 'Pin Message', icon: 'pin', onClick: () => togglePin(msg) });
		items.push({ label: 'Copy Text', icon: 'copy', onClick: () => copyText(msg.content) });
		items.push({ label: 'Copy Message ID', icon: 'copy', onClick: () => copyText(String(msg.id)) });
		items.push({ label: 'Copy User ID', icon: 'copy', onClick: () => copyText(String(msg.sender.id)) });
		if (!own) items.push({ label: 'Report Message', icon: 'bell', onClick: () => openReportModal({ target: msg.sender, messageId: msg.id }) });

		const menu = h('div', { class: 'context-menu' });
		for (const item of items) {
			const btn = h('button', { class: 'context-item' + (item.danger ? ' danger' : '') },
				icon(item.icon),
				h('span', {}, item.label)
			);
			btn.addEventListener('click', ev => {
				ev.stopPropagation();
				closeContextMenus();
				item.onClick();
			});
			menu.append(btn);
		}
		const x = Math.max(8, Math.min(e.clientX, window.innerWidth - 230));
		const y = Math.max(8, Math.min(e.clientY, window.innerHeight - 210));
		menu.style.left = x + 'px';
		menu.style.top = y + 'px';
		document.body.append(menu);
		setTimeout(() => document.addEventListener('click', closeContextMenus, { once: true }), 0);
		const onKey = ev => {
			if (ev.key === 'Escape') {
				closeContextMenus();
				document.removeEventListener('keydown', onKey);
			}
		};
		document.addEventListener('keydown', onKey);
	}

	function startReply(msg) {
		state.replyTo = msg;
		state.editingMessage = null;
		renderMain();
		setTimeout(() => document.querySelector('.composer textarea')?.focus(), 0);
	}

	function scrollToMessage(id) {
		const el = document.querySelector(`.msg[data-id="${id}"]`);
		if (!el) {
			toast('that message is not loaded');
			return;
		}
		el.scrollIntoView({ behavior: 'smooth', block: 'center' });
		el.classList.add('flash');
		setTimeout(() => el.classList.remove('flash'), 1400);
	}

	function openEditMessage(msg) {
		const ta = h('textarea', { class: 'input', rows: '5', maxlength: '4000' });
		ta.value = msg.content;
		const m = showModal({
			title: 'edit Message',
			body: h('div', { class: 'field' }, ta),
			actions: [
				{ label: 'cancel', onClick: () => m.close() },
				{
					label: 'save', class: 'primary', onClick: async () => {
						const content = ta.value.trim();
						if (!content) {
							toast('message cannot be empty');
							return;
						}
						try {
							const res = await api('/api/messages/' + msg.id, { method: 'PATCH', body: { content } });
							applyEditedMessage(res.message);
							toast('message edited', 'ok');
							m.close();
						} catch (err) {
							toast(err.message);
						}
					}
				}
			]
		});
		setTimeout(() => ta.focus(), 0);
	}

	function confirmDeleteMessage(msg) {
		const m = showModal({
			title: 'delete Message',
			subtitle: 'this cannot be undone.',
			body: h('div', { class: 'modal-sub' }, 'delete this message?'),
			actions: [
				{ label: 'Cancel', onClick: () => m.close() },
				{
					label: 'Delete', class: 'danger', onClick: async () => {
						try {
							await api('/api/messages/' + msg.id, { method: 'DELETE' });
							removeMessage(msg.id);
							toast('message deleted', 'ok');
							m.close();
						} catch (err) {
							toast(err.message);
						}
					}
				}
			]
		});
	}

	async function togglePin(msg) {
		try {
			const res = await api('/api/messages/' + msg.id + '/pin', {
				method: 'POST',
				body: { pinned: !msg.pinned }
			});
			const current = state.messages.find(m => m.id === msg.id);
			if (current) {
				current.pinned = res.pinned;
				current.pinned_at = res.pinned_at;
				renderMessages();
			}
		} catch (err) {
			toast(err.message);
		}
	}

	async function openPinned() {
		if (!state.active) return;
		try {
			const data = await api(`/api/conversations/${state.active.conversationId}/pinned`);
			const list = h('div', { class: 'pinned-list' });
			if (!data.messages || data.messages.length === 0) {
				list.append(h('div', { class: 'empty' }, h('h3', {}, 'No pinned messages'), h('p', {}, 'Right-click a message and pin it.')));
			} else {
				for (const msg of data.messages) {
					const content = h('div', { class: 'pinned-content' });
					renderMarkdown(content, msg.content || '');
					const item = h('div', { class: 'pinned-item' },
						avatar(msg.sender, 30),
						h('div', { class: 'pinned-body' },
							h('div', { class: 'pinned-head' },
								h('span', { class: 'pinned-author' }, displayName(msg.sender)),
								h('span', { class: 'pinned-time' }, formatTime(msg.pinned_at || msg.created_at))
							),
							content,
							attachmentsEl(msg.attachments)
						)
					);
					list.append(item);
				}
			}
			const m = showModal({
				title: 'Pinned Messages',
				subtitle: state.active.kind === 'channel' ? '#' + state.active.name : '@' + displayName(state.active.user),
				body: list,
				actions: [{ label: 'Done', class: 'primary', onClick: () => m.close() }]
			});
			m.card.classList.add('pinned-modal');
		} catch (err) {
			toast(err.message);
		}
	}

	function applyEditedMessage(msg) {
		if (!msg || !msg.id) return;
		const current = state.messages.find(m => m.id === msg.id);
		if (!current) return;
		current.content = msg.content;
		current.edited_at = msg.edited_at;
		renderMessages();
	}

	function removeMessage(id) {
		state.messages = state.messages.filter(m => m.id !== id);
		state.messageIds.delete(id);
		renderMessages();
	}

	function addServerModal() {
		const nameInput = h('input', { class: 'input', placeholder: 'my cool server', maxlength: '50' });
		const codeInput = h('input', { class: 'input', placeholder: 'INVITE CODE', maxlength: '16', style: 'text-transform:uppercase' });
		const createBtn = h('button', { class: 'btn primary' }, 'Create server');
		const joinBtn = h('button', { class: 'btn ghost' }, 'Join server');
		const body = h('div', {},
			h('label', {}, 'Create a server'),
			nameInput,
			h('div', { class: 'modal-actions', style: 'justify-content:flex-start;margin-top:10px' }, createBtn),
			h('div', { class: 'modal-section' },
				h('label', {}, 'join with an invite code!'),
				codeInput,
				h('div', { class: 'modal-actions', style: 'justify-content:flex-start;margin-top:10px' }, joinBtn)
			)
		);
		const m = showModal({
			title: 'add a server',
			subtitle: 'make your own place, or join one with a code.',
			body,
			actions: [{ label: 'Cancel', onClick: () => m.close() }]
		});
		createBtn.addEventListener('click', async () => {
			const name = nameInput.value.trim();
			if (name.length < 2) { toast('server name is too short'); return; }
			createBtn.disabled = true;
			try {
				const res = await api('/api/servers', { method: 'POST', body: { name } });
				m.close();
				await refreshBootstrap();
				const srv = findServer(res.server_id);
				if (srv) openServer(srv);
			} catch (err) {
				toast(err.message);
				createBtn.disabled = false;
			}
		});
		joinBtn.addEventListener('click', async () => {
			const code = codeInput.value.trim().toUpperCase();
			if (!code) { toast('enter an invite code'); return; }
			joinBtn.disabled = true;
			try {
				const res = await api('/api/invites/' + encodeURIComponent(code), { method: 'POST' });
				m.close();
				await refreshBootstrap();
				const srv = findServer(res.server_id);
				if (srv) openServer(srv);
			} catch (err) {
				toast(err.message);
				joinBtn.disabled = false;
			}
		});
		nameInput.addEventListener('keydown', e => { if (e.key === 'Enter') createBtn.click(); });
		codeInput.addEventListener('keydown', e => { if (e.key === 'Enter') joinBtn.click(); });
	}

	function channelModal(server, defaultKind = 'text') {
		const input = h('input', { class: 'input', placeholder: 'new-channel', maxlength: '40' });
		const kind = h('select', { class: 'input' },
			h('option', { value: 'text' }, 'Text channel'),
			h('option', { value: 'voice' }, 'Voice channel')
		);
		kind.value = defaultKind === 'voice' ? 'voice' : 'text';
		const m = showModal({
			title: 'create a channel',
			subtitle: 'text channels are for messages. voice channels are for talking :3',
			body: h('div', {},
				h('div', { class: 'field' }, h('label', {}, 'Channel name'), input),
				h('div', { class: 'field' }, h('label', {}, 'Channel type'), kind)
			),
			actions: [
				{ label: 'Cancel', onClick: () => m.close() },
				{
					label: 'Create', class: 'primary', onClick: async () => {
						const name = input.value.trim();
						if (!name) { toast('enter a pretty channel name'); return; }
						try {
							const res = await api(`/api/servers/${server.id}/channels`, { method: 'POST', body: { name, kind: kind.value } });
							m.close();
							await refreshBootstrap();
							const found = findChannel(res.conversation_id);
							if (!found) return;
							if (found.channel.kind === 'voice') openVoiceChannel(found.channel, found.server);
							else openConversation({
								kind: 'channel',
								conversationId: found.channel.conversation_id,
								name: found.channel.name,
								topic: found.channel.topic,
								serverId: found.server.id,
								serverName: found.server.name
							});
						} catch (err) {
							toast(err.message);
						}
					}
				}
			]
		});
		input.addEventListener('keydown', e => { if (e.key === 'Enter') e.currentTarget.closest('.modal').querySelector('.btn.primary')?.click(); });
		setTimeout(() => input.focus(), 0);
	}

	function openServerSettings(server) {
		const s = findServer(server.id) || server;
		const preview = h('div', { class: 'settings-icon' },
			s.icon_url
				? h('img', { src: s.icon_url, alt: '' })
				: h('span', { class: 'server-initial' }, initials(s.name))
		);
		const fileInput = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif' });
		const uploadBtn = h('button', { class: 'btn small' }, 'upload icon');
		const removeBtn = h('button', { class: 'btn ghost small' }, 'Remove');
		uploadBtn.addEventListener('click', async () => {
			if (!fileInput.files || !fileInput.files[0]) {
				toast('choose an image first');
				return;
			}
			uploadBtn.disabled = true;
			try {
				const fd = new FormData();
				fd.append('icon', fileInput.files[0]);
				const res = await api(`/api/servers/${s.id}/icon`, { method: 'POST', body: fd });
				s.icon_url = res.icon_url + '?t=' + Date.now();
				preview.replaceChildren(h('img', { src: s.icon_url, alt: '' }));
				renderRail();
				toast('Server icon updated', 'ok');
			} catch (err) {
				toast(err.message);
			} finally {
				uploadBtn.disabled = false;
			}
		});
		removeBtn.addEventListener('click', async () => {
			try {
				await api(`/api/servers/${s.id}/icon`, { method: 'DELETE' });
				s.icon_url = '';
				preview.replaceChildren(h('span', { class: 'server-initial' }, initials(s.name)));
				renderRail();
				toast('Server icon removed', 'ok');
			} catch (err) {
				toast(err.message);
			}
		});

		const rolesBody = h('div', { class: 'settings-list' });
		if (!s.roles || s.roles.length === 0) {
			rolesBody.append(h('div', { class: 'sidebar-hint' }, 'no roles yet, make one below.'));
		} else {
			for (const role of s.roles) {
				const del = h('button', { class: 'icon-btn', title: 'delete role' }, icon('trash'));
				del.addEventListener('click', () => {
					const dm = showModal({
						title: 'Delete Role',
						subtitle: role.name,
						body: h('p', { class: 'modal-sub' }, 'members with this role will lose it.'),
						actions: [
							{ label: 'Cancel', onClick: () => dm.close() },
							{
								label: 'Delete', class: 'danger', onClick: async () => {
									try {
										await api(`/api/servers/${s.id}/roles/${role.id}`, { method: 'DELETE' });
										toast('role deleted', 'ok');
										dm.close();
										m.close();
										await refreshBootstrap();
										const updated = findServer(s.id);
										if (updated) openServerSettings(updated);
									} catch (err) {
										toast(err.message);
									}
								}
							}
						]
					});
				});
				rolesBody.append(h('div', { class: 'settings-row' },
					h('span', { class: 'role-dot', style: `background:${role.color}` }),
					h('span', { class: 'settings-name' }, role.name),
					del
				));
			}
		}
		const roleName = h('input', { class: 'input', placeholder: 'Role name', maxlength: '32' });
		const roleColor = h('input', { type: 'color', class: 'color-input', value: '#8d99ad' });
		const addRole = h('button', { class: 'btn primary small' }, 'Add role');
		addRole.addEventListener('click', async () => {
			const name = roleName.value.trim();
			if (!name) { toast('enter a role name'); return; }
			addRole.disabled = true;
			try {
				await api(`/api/servers/${s.id}/roles`, { method: 'POST', body: { name, color: roleColor.value } });
				toast('Role created', 'ok');
				m.close();
				await refreshBootstrap();
				const updated = findServer(s.id);
				if (updated) openServerSettings(updated);
			} catch (err) {
				toast(err.message);
				addRole.disabled = false;
			}
		});

		const membersBody = h('div', { class: 'settings-list' });
		for (const member of s.members) {
			const sysSelect = h('select', { class: 'input small-select system-select' });
			if (member.role === 'owner') {
				sysSelect.append(h('option', { value: 'owner' }, 'Owner'));
				sysSelect.disabled = true;
			} else {
				sysSelect.append(
					h('option', { value: 'member' }, 'Member'),
					h('option', { value: 'mod' }, 'Mod'),
					h('option', { value: 'admin' }, 'Admin')
				);
				sysSelect.value = member.role;
				sysSelect.addEventListener('change', async () => {
					sysSelect.disabled = true;
					try {
						await api(`/api/servers/${s.id}/members/${member.id}/system-role`, {
							method: 'POST',
							body: { role: sysSelect.value }
						});
						toast('System role updated', 'ok');
						m.close();
						await refreshBootstrap();
						const updated = findServer(s.id);
						if (updated) openServerSettings(updated);
					} catch (err) {
						toast(err.message);
						sysSelect.disabled = false;
					}
				});
			}
			const select = h('select', { class: 'input small-select' });
			select.append(h('option', { value: '0' }, 'No color role'));
			for (const role of s.roles || []) {
				select.append(h('option', { value: String(role.id) }, role.name));
			}
			select.value = String(member.role_id || 0);
			select.addEventListener('change', async () => {
				select.disabled = true;
				try {
					await api(`/api/servers/${s.id}/members/${member.id}/role`, {
						method: 'POST',
						body: { role_id: Number(select.value) }
					});
					toast('Color role updated', 'ok');
					m.close();
					await refreshBootstrap();
					const updated = findServer(s.id);
					if (updated) openServerSettings(updated);
				} catch (err) {
					toast(err.message);
					select.disabled = false;
				}
			});
			membersBody.append(h('div', { class: 'settings-member' },
				avatar(member, 30),
				h('div', { class: 'settings-member-info' },
					h('div', { class: 'settings-name' }, displayName(member)),
					h('div', { class: 'settings-tag' }, member.role === 'owner' ? 'Owner' : member.role === 'admin' ? 'Admin' : member.role === 'mod' ? 'Mod' : 'Member')
				),
				sysSelect,
				select
			));
		}

		let mediaEmojiName, mediaEmojiFile, mediaStickerName, mediaStickerFile;
		const reopen = async () => {
			m.close();
			await refreshBootstrap();
			const updated = findServer(s.id);
			if (updated) openServerSettings(updated);
		};
		const mediaList = (kind, items) => {
			const host = h('div', { class: 'settings-list' });
			if (!items || items.length === 0) {
				host.append(h('div', { class: 'sidebar-hint' }, kind === 'emoji' ? 'no emojis yet, meow.' : 'no stickers yet, meow.'));
				return host;
			}
			for (const item of items) {
				const del = h('button', { class: 'icon-btn', title: `delete ${kind}` }, icon('trash'));
				del.addEventListener('click', async () => {
					try {
						await api(`/api/servers/${s.id}/${kind}s/${item.id}`, { method: 'DELETE' });
						toast(`${kind} deleted`, 'ok');
						await reopen();
					} catch (err) {
						toast(err.message);
					}
				});
				host.append(h('div', { class: 'settings-row settings-media-row' },
					h('img', { class: 'settings-media-preview', src: item.url, alt: item.name }),
					h('span', { class: 'settings-name' }, kind === 'emoji' ? `:${item.name}:` : item.name),
					del
				));
			}
			return host;
		};
		mediaEmojiName = h('input', { class: 'input', placeholder: 'emoji_name', maxlength: '32' });
		mediaEmojiFile = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif', class: 'settings-file-input' });
		const emojiChoose = h('label', { class: 'btn small upload-btn' }, 'Choose file', mediaEmojiFile);
		const emojiUpload = h('button', { class: 'btn small' }, 'Upload emoji');
		emojiUpload.addEventListener('click', async () => {
			if (!mediaEmojiFile.files || !mediaEmojiFile.files[0]) { toast('choose an emoji image first'); return; }
			emojiUpload.disabled = true;
			try {
				const fd = new FormData();
				fd.append('name', mediaEmojiName.value.trim());
				fd.append('emoji', mediaEmojiFile.files[0]);
				await api(`/api/servers/${s.id}/emojis`, { method: 'POST', body: fd });
				toast('emoji added, meow', 'ok');
				await reopen();
			} catch (err) {
				toast(err.message);
			} finally {
				emojiUpload.disabled = false;
			}
		});
		mediaStickerName = h('input', { class: 'input', placeholder: 'sticker name', maxlength: '32' });
		mediaStickerFile = h('input', { type: 'file', accept: 'image/png,image/jpeg,image/webp,image/gif', class: 'settings-file-input' });
		const stickerChoose = h('label', { class: 'btn small upload-btn' }, 'Choose file', mediaStickerFile);
		const stickerUpload = h('button', { class: 'btn small' }, 'Upload sticker');
		stickerUpload.addEventListener('click', async () => {
			if (!mediaStickerFile.files || !mediaStickerFile.files[0]) { toast('choose a sticker image first'); return; }
			stickerUpload.disabled = true;
			try {
				const fd = new FormData();
				fd.append('name', mediaStickerName.value.trim());
				fd.append('sticker', mediaStickerFile.files[0]);
				await api(`/api/servers/${s.id}/stickers`, { method: 'POST', body: fd });
				toast('sticker added, meow', 'ok');
				await reopen();
			} catch (err) {
				toast(err.message);
			} finally {
				stickerUpload.disabled = false;
			}
		});

		const body = h('div', { class: 'settings-body' },
			h('div', { class: 'settings-section' },
				h('div', { class: 'settings-title' }, 'Server icon'),
				h('div', { class: 'settings-icon-row' }, preview, h('div', { class: 'settings-icon-actions' }, fileInput, h('div', { class: 'copy-row', style: 'justify-content:flex-start' }, uploadBtn, removeBtn)))
			),
			h('div', { class: 'settings-section' },
				h('div', { class: 'settings-title' }, 'Emojis'),
				mediaList('emoji', s.emojis || []),
				h('div', { class: 'settings-inline' }, mediaEmojiName, emojiChoose, emojiUpload)
			),
			h('div', { class: 'settings-section' },
				h('div', { class: 'settings-title' }, 'Stickers'),
				mediaList('sticker', s.stickers || []),
				h('div', { class: 'settings-inline' }, mediaStickerName, stickerChoose, stickerUpload)
			),
			h('div', { class: 'settings-section' },
				h('div', { class: 'settings-title' }, 'Roles'),
				rolesBody,
				h('div', { class: 'settings-inline' }, roleName, roleColor, addRole)
			),
			h('div', { class: 'settings-section' },
				h('div', { class: 'settings-title' }, 'Members & roles'),
				membersBody
			)
		);
		const m = showModal({
			title: 'Server Settings',
			subtitle: s.name,
			body,
			actions: [{ label: 'Done', class: 'primary', onClick: () => m.close() }]
		});
		m.card.classList.add('settings-modal');
	}

	function inviteModal(server) {
		const link = location.origin + '/#/invite/' + server.invite_code;
		const body = h('div', {},
			h('div', { class: 'invite-box' },
				h('div', { class: 'invite-code' }, server.invite_code),
				h('div', { class: 'invite-url' }, link),
				h('div', { class: 'copy-row' },
					h('button', { class: 'btn small', onclick: () => copyText(server.invite_code) }, icon('copy'), 'Copy code'),
					h('button', { class: 'btn small', onclick: () => copyText(link) }, icon('copy'), 'Copy link')
				)
			),
			h('p', { class: 'modal-sub', style: 'margin-top:14px;margin-bottom:0' }, 'Anyone with this link can join the server.')
		);
		const m = showModal({
			title: 'Invite people',
			subtitle: server.name,
			body,
			actions: [{ label: 'Done', class: 'primary', onClick: () => m.close() }]
		});
	}



	function findVoiceChannel(channelID) {
		for (const server of state.servers) {
			const channel = server.channels.find(c => c.id === channelID && c.kind === 'voice');
			if (channel) return { channel, server };
		}
		return null;
	}

	function voiceUser(p) {
		return {
			id: p.user_id || p.id,
			username: p.username || '',
			display_name: p.display_name || p.username || 'unknown',
			avatar_url: p.avatar_url || '',
			nameplate: p.nameplate || ''
		};
	}

	function voiceParticipantInfo(userID) {
		for (const server of state.servers) {
			const member = server.members.find(m => m.id === userID);
			if (member) return voiceUser(member);
		}
		return { id: userID, username: 'unknown', display_name: 'unknown', avatar_url: '', nameplate: '' };
	}

	function openVoiceChannel(channel, server) {
		state.active = {
			kind: 'voice',
			voiceChannelId: channel.id,
			conversationId: channel.conversation_id,
			name: channel.name,
			topic: channel.topic,
			serverId: server.id,
			serverName: server.name
		};
		state.messages = [];
		state.messageIds.clear();
		state.draft = '';
		state.pendingFiles = [];
		state.replyTo = null;
		state.editingMessage = null;
		state.memberSearch = '';
		const target = '#/voice/' + channel.id;
		if (location.hash !== target) history.pushState(null, '', target);
		renderApp();
	}

	function voiceParticipantRow(p, srv) {
		const u = voiceUser(p);
		const name = h('span', { class: 'voice-member-name' }, displayName(u));
		if (u.nameplate) name.style.color = u.nameplate;
		const row = h('button', {
			class: 'voice-member' + (state.voice.speaking.has(String(p.user_id)) ? ' speaking' : ''),
			dataset: { voiceUser: String(p.user_id) },
			onclick: () => openProfile(p.user_id, srv.id)
		},
			avatar(u, 24, { status: false }),
			name,
			p.muted ? h('span', { class: 'voice-member-icon', title: 'Muted' }, icon('mic')) : null,
			p.deafened ? h('span', { class: 'voice-member-icon', title: 'Deafened' }, icon('headphones')) : null
		);
		return row;
	}

	function voiceStatusPanel() {
		if (!state.voice.channelId) return null;
		const isCall = !!state.voice.callConvId;
		const found = isCall ? null : findVoiceChannel(state.voice.channelId);
		const name = isCall
			? 'Call with ' + (state.dmCall.user ? displayName(state.dmCall.user) : 'someone')
			: (found ? found.channel.name : 'voice');
		return h('div', { class: 'voice-status' },
			h('div', { class: 'voice-status-head' },
				icon('speaker'),
				h('span', {}, state.voice.status === 'connecting' ? 'Connecting…' : 'Voice Connected')
			),
			h('div', { class: 'voice-status-name' }, name),
			h('div', { class: 'voice-status-actions' },
				h('button', {
					class: 'voice-status-btn' + (state.voice.muted ? ' active' : ''),
					title: state.voice.muted ? 'Unmute' : 'Mute',
					onclick: toggleVoiceMute
				}, icon('mic')),
				h('button', {
					class: 'voice-status-btn' + (state.voice.deafened ? ' active' : ''),
					title: state.voice.deafened ? 'Undeafen' : 'Deafen',
					onclick: toggleVoiceDeafen
				}, icon('headphones')),
				h('button', {
					class: 'voice-status-btn leave',
					title: 'Disconnect',
					onclick: () => leaveVoice()
				}, icon('x'))
			)
		);
	}

	function voiceRoomParticipants(channelID) {
		const list = (state.voiceRooms.get(channelID) || []).slice();
		if (state.voice.status !== 'idle' && state.voice.channelId === channelID && state.me) {
			if (!list.some(p => p.user_id === state.me.id)) {
				list.unshift({
					user_id: state.me.id,
					username: state.me.username,
					display_name: displayName(state.me),
					avatar_url: state.me.avatar_url,
					nameplate: state.me.nameplate,
					muted: state.voice.muted,
					deafened: state.voice.deafened
				});
			}
		}
		return list;
	}

	function voiceTile(p) {
		const u = voiceUser(p);
		return h('div', {
			class: 'voice-tile clickable' + (state.voice.speaking.has(String(p.user_id)) ? ' speaking' : ''),
			dataset: { voiceUser: String(p.user_id) },
			onclick: () => openProfile(p.user_id, state.active?.serverId)
		},
			h('div', { class: 'voice-tile-avatar' }, avatar(u, 72)),
			h('div', { class: 'voice-tile-name' }, displayName(u)),
			h('div', { class: 'voice-tile-state' },
				p.muted ? icon('mic') : null,
				p.deafened ? icon('headphones') : null
			)
		);
	}

	function buildVoiceRoom() {
		const active = state.active;
		const found = findVoiceChannel(active.voiceChannelId);
		const connected = state.voice.status === 'joined' && state.voice.channelId === active.voiceChannelId;
		const connecting = state.voice.status === 'connecting' && state.voice.channelId === active.voiceChannelId;
		const participants = voiceRoomParticipants(active.voiceChannelId);
		const header = h('div', { class: 'chat-header' },
			h('button', {
				class: 'icon-btn mobile-toggle',
				title: 'Channels',
				onclick: () => document.getElementById('sidebar')?.classList.toggle('open')
			}, icon('menu')),
			h('div', { class: 'chat-title voice-chat-title' }, icon('speaker'), h('span', {}, active.name)),
			h('div', { class: 'chat-header-actions' },
				h('button', {
					class: 'chat-header-icon',
					title: 'Member List',
					onclick: () => document.getElementById('members')?.scrollIntoView({ behavior: 'smooth' })
				}, icon('users'))
			)
		);
		const tiles = participants.length
			? participants.map(voiceTile)
			: [h('div', { class: 'voice-empty' }, 'No one is in here yet :3')];
		const controls = h('div', { class: 'voice-controls' },
			connected ? h('div', { class: 'voice-control-group' },
				h('button', {
					class: 'voice-control' + (state.voice.muted ? ' active' : ''),
					title: state.voice.muted ? 'Unmute' : 'Mute',
					onclick: toggleVoiceMute
				}, icon('mic')),
				h('button', {
					class: 'voice-control' + (state.voice.deafened ? ' active' : ''),
					title: state.voice.deafened ? 'Undeafen' : 'Deafen',
					onclick: toggleVoiceDeafen
				}, icon('headphones')),
				h('button', {
					class: 'voice-control leave',
					title: 'Disconnect',
					onclick: () => leaveVoice()
				}, icon('phone'))
			) : h('button', {
				class: 'btn primary voice-join',
				disabled: connecting,
				onclick: () => { if (found) joinVoice(found.channel); }
			}, connecting ? 'Connecting…' : 'Join Voice')
		);
		return h('div', { class: 'chat voice-room' },
			header,
			h('div', { class: 'voice-stage' },
				h('div', { class: 'voice-stage-head' },
					h('div', { class: 'voice-stage-icon' }, icon('speaker')),
					h('div', {},
						h('div', { class: 'voice-stage-title' }, active.name),
						h('div', { class: 'voice-stage-sub' }, connected ? 'You are connected.' : participants.length ? `${participants.length} connected` : 'Voice channel')
					)
				),
				h('div', { class: 'voice-tiles' }, ...tiles),
				controls,
				h('div', { class: 'voice-hint' }, 'voice uses your microphone. headphones are recommended :3')
			)
		);
	}

	async function connectVoice({ channelId, callConvId, serverId }) {
		if (!channelId && !callConvId) return;
		if (state.voice.status !== 'idle') await leaveVoice(true);
		if (!state.ws || state.ws.readyState !== WebSocket.OPEN) {
			toast('websocket is not connected, meow');
			return;
		}
		if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia) {
			toast('this browser cannot do microphone stuff :3');
			return;
		}
		state.voice.channelId = callConvId ? -callConvId : channelId;
		state.voice.callConvId = callConvId || null;
		state.voice.serverId = serverId || null;
		state.voice.status = 'connecting';
		renderSidebar();
		if (state.active?.kind === 'voice') renderMain();
		try {
			const stream = await navigator.mediaDevices.getUserMedia({
				audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true },
				video: false
			});
			state.voice.localStream = stream;
			applyVoiceTrackState();
			startVoiceMeter(String(state.me.id), stream);
			const payload = callConvId
				? { type: 'voice_join', call_conversation_id: callConvId }
				: { type: 'voice_join', channel_id: channelId };
			if (!sendVoice(payload)) {
				cleanupVoice();
				renderSidebar();
				if (state.active?.kind === 'voice') renderMain();
				toast('could not join voice, meow');
			}
		} catch (err) {
			cleanupVoice();
			renderSidebar();
			if (state.active?.kind === 'voice') renderMain();
			toast('microphone access was denied or failed');
		}
	}

	async function joinVoice(channel) {
		if (!channel) return;
		if (state.voice.status === 'joined' && state.voice.channelId === channel.id) return;
		await connectVoice({ channelId: channel.id, serverId: activeServer()?.id || null });
	}

	function leaveVoice(quiet) {
		if (state.voice.channelId) sendVoice({ type: 'voice_leave' });
		cleanupVoice();
		renderSidebar();
		if (state.active?.kind === 'voice') renderMain();
		if (!quiet) toast('left voice :3');
	}

	function cleanupVoice() {
		for (const peer of state.voice.peers.values()) {
			try { peer.pc.close(); } catch {}
			if (peer.audio) {
				peer.audio.pause();
				peer.audio.srcObject = null;
				peer.audio.remove();
			}
		}
		state.voice.peers.clear();
		for (const [key, analyser] of state.voice.analysers) stopVoiceMeter(key);
		state.voice.analysers.clear();
		if (state.voice.meterTimer) {
			clearInterval(state.voice.meterTimer);
			state.voice.meterTimer = null;
		}
		if (state.voice.audioCtx) {
			state.voice.audioCtx.close().catch(() => {});
			state.voice.audioCtx = null;
		}
		if (state.voice.localStream) {
			for (const track of state.voice.localStream.getTracks()) track.stop();
			state.voice.localStream = null;
		}
		state.voice.speaking.clear();
		state.voice.status = 'idle';
		state.voice.channelId = null;
		state.voice.callConvId = null;
		state.voice.serverId = null;
	}

	function callDurationText() {
		if (!state.dmCall.startedAt) return '0:00';
		const secs = Math.max(0, Math.floor((Date.now() - state.dmCall.startedAt) / 1000));
		return Math.floor(secs / 60) + ':' + String(secs % 60).padStart(2, '0');
	}

	function startCallTimer() {
		if (state.dmCall.timer) return;
		state.dmCall.timer = setInterval(() => {
			document.querySelectorAll('[data-call-timer]').forEach(el => {
				el.textContent = callDurationText();
			});
		}, 1000);
	}

	function resetDMCall(render = true) {
		if (state.dmCall.incomingModal) {
			try { state.dmCall.incomingModal.close(); } catch {}
		}
		if (state.dmCall.timer) clearInterval(state.dmCall.timer);
		if (state.dmCall.ringTimer) clearTimeout(state.dmCall.ringTimer);
		state.dmCall = {
			conversationId: null,
			status: 'idle',
			user: null,
			startedAt: 0,
			timer: null,
			ringTimer: null,
			incomingModal: null
		};
		if (render) renderMain();
	}

	function startDMCall(user, conversationId) {
		if (!user || !conversationId || state.dmCall.status !== 'idle') return;
		if (!sendVoice({ type: 'dm_call_start', conversation_id: conversationId })) {
			toast('websocket is not connected, meow');
			return;
		}
		state.dmCall.conversationId = conversationId;
		state.dmCall.user = user;
		state.dmCall.status = 'ringing';
		state.dmCall.ringTimer = setTimeout(() => {
			if (state.dmCall.status === 'ringing' && state.dmCall.conversationId === conversationId) {
				sendVoice({ type: 'dm_call_cancel', conversation_id: conversationId });
				toast('no answer, meow');
				resetDMCall();
			}
		}, 45000);
		renderMain();
	}

	function acceptDMCall() {
		const conversationId = state.dmCall.conversationId;
		if (!conversationId) return;
		if (state.dmCall.incomingModal) {
			state.dmCall.incomingModal.close();
			state.dmCall.incomingModal = null;
		}
		sendVoice({ type: 'dm_call_accept', conversation_id: conversationId });
		const dm = state.dms.find(d => d.conversation_id === conversationId);
		if (dm && !(state.active?.kind === 'dm' && state.active.conversationId === conversationId)) {
			openConversation({ kind: 'dm', conversationId, user: dm.user, name: dm.user.username });
		}
		state.dmCall.status = 'active';
		state.dmCall.startedAt = Date.now();
		startCallTimer();
		connectVoice({ callConvId: conversationId });
		renderMain();
	}

	function declineDMCall() {
		if (state.dmCall.conversationId) sendVoice({ type: 'dm_call_decline', conversation_id: state.dmCall.conversationId });
		resetDMCall();
	}

	function cancelDMCall() {
		if (state.dmCall.conversationId) sendVoice({ type: 'dm_call_cancel', conversation_id: state.dmCall.conversationId });
		resetDMCall();
	}

	function hangupDMCall() {
		if (state.voice.callConvId) leaveVoice(true);
		resetDMCall();
	}

	function dmCallBar() {
		const call = state.dmCall;
		if (call.status === 'idle' || !call.user) return null;
		if (state.active?.kind !== 'dm' || state.active.conversationId !== call.conversationId) return null;
		const name = h('div', { class: 'dm-call-name' }, displayName(call.user));
		if (call.user.nameplate) name.style.color = call.user.nameplate;
		const statusText = call.status === 'ringing' ? 'Ringing…' : call.status === 'incoming' ? 'Incoming call…' : 'In call';
		const controls = h('div', { class: 'dm-call-controls' });
		if (call.status === 'ringing') {
			controls.append(h('button', { class: 'dm-call-btn end', title: 'Cancel', onclick: cancelDMCall }, icon('phone')));
		} else if (call.status === 'incoming') {
			controls.append(
				h('button', { class: 'dm-call-btn end', title: 'Decline', onclick: declineDMCall }, icon('phone')),
				h('button', { class: 'dm-call-btn ok', title: 'Accept', onclick: acceptDMCall }, icon('phone'))
			);
		} else {
			controls.append(
				h('button', {
					class: 'dm-call-btn' + (state.voice.muted ? ' active' : ''),
					title: state.voice.muted ? 'Unmute' : 'Mute',
					onclick: toggleVoiceMute
				}, icon('mic')),
				h('button', {
					class: 'dm-call-btn' + (state.voice.deafened ? ' active' : ''),
					title: state.voice.deafened ? 'Undeafen' : 'Deafen',
					onclick: toggleVoiceDeafen
				}, icon('headphones')),
				h('button', { class: 'dm-call-btn end', title: 'Hang up', onclick: hangupDMCall }, icon('phone'))
			);
		}
		return h('div', { class: 'dm-call-bar' },
			avatar(call.user, 32),
			h('div', { class: 'dm-call-info' },
				name,
				h('div', { class: 'dm-call-status' },
					statusText,
					call.status === 'active' ? h('span', { class: 'dm-call-timer', dataset: { callTimer: '1' } }, callDurationText()) : null
				)
			),
			controls
		);
	}

	function applyVoiceTrackState() {
		if (!state.voice.localStream) return;
		const enabled = !state.voice.muted && !state.voice.deafened;
		for (const track of state.voice.localStream.getAudioTracks()) track.enabled = enabled;
		for (const peer of state.voice.peers.values()) {
			if (peer.audio) peer.audio.muted = state.voice.deafened;
		}
	}

	function toggleVoiceMute() {
		if (state.voice.status === 'idle' || !state.voice.channelId) {
			toast('join a voice channel first :3');
			return;
		}
		state.voice.muted = !state.voice.muted;
		applyVoiceTrackState();
		sendVoice({ type: 'voice_state', muted: state.voice.muted, deafened: state.voice.deafened });
		renderSidebar();
		if (state.active?.kind === 'voice') renderMain();
	}

	function toggleVoiceDeafen() {
		if (state.voice.status === 'idle' || !state.voice.channelId) {
			toast('join a voice channel first :3');
			return;
		}
		state.voice.deafened = !state.voice.deafened;
		applyVoiceTrackState();
		sendVoice({ type: 'voice_state', muted: state.voice.muted, deafened: state.voice.deafened });
		renderSidebar();
		if (state.active?.kind === 'voice') renderMain();
	}

	function sendVoice(payload) {
		if (!state.ws || state.ws.readyState !== WebSocket.OPEN) return false;
		try {
			state.ws.send(JSON.stringify(payload));
			return true;
		} catch {
			return false;
		}
	}

	function voicePeer(participant, initiate) {
		const id = participant.user_id || participant.id;
		if (!id) return null;
		let peer = state.voice.peers.get(id);
		if (peer) {
			peer.participant = participant;
			return peer;
		}
		const pc = new RTCPeerConnection({
			iceServers: [{ urls: ['stun:stun.l.google.com:19302', 'stun:stun1.l.google.com:19302'] }]
		});
		const audio = new Audio();
		audio.autoplay = true;
		audio.playsInline = true;
		audio.muted = state.voice.deafened;
		audio.className = 'voice-audio';
		document.body.append(audio);
		peer = { pc, audio, participant, pending: [] };
		state.voice.peers.set(id, peer);
		if (state.voice.localStream) {
			for (const track of state.voice.localStream.getTracks()) pc.addTrack(track, state.voice.localStream);
		}
		pc.onicecandidate = e => {
			if (!e.candidate) return;
			sendVoice({ type: 'voice_signal', to_user_id: id, data: { type: 'ice', candidate: e.candidate } });
		};
		pc.ontrack = e => {
			audio.srcObject = e.streams[0];
			audio.play().catch(() => {});
			startVoiceMeter(String(id), e.streams[0]);
		};
		pc.onconnectionstatechange = () => {
			if (pc.connectionState === 'failed' || pc.connectionState === 'closed') {
				closeVoicePeer(id);
			}
		};
		if (initiate) makeVoiceOffer(id).catch(() => {});
		return peer;
	}

	async function makeVoiceOffer(id) {
		const peer = state.voice.peers.get(id);
		if (!peer) return;
		const offer = await peer.pc.createOffer();
		await peer.pc.setLocalDescription(offer);
		sendVoice({
			type: 'voice_signal',
			to_user_id: id,
			data: { type: 'offer', sdp: peer.pc.localDescription }
		});
	}

	async function handleVoiceSignal(data) {
		const from = data.from_user_id;
		const sig = data.data;
		if (!from || !sig) return;
		const participant = voiceParticipantInfo(from);
		const peer = voicePeer(participant, false);
		if (!peer) return;
		try {
			if (sig.type === 'offer') {
				await peer.pc.setRemoteDescription(sig.sdp);
				for (const candidate of peer.pending) {
					await peer.pc.addIceCandidate(candidate).catch(() => {});
				}
				peer.pending = [];
				const answer = await peer.pc.createAnswer();
				await peer.pc.setLocalDescription(answer);
				sendVoice({
					type: 'voice_signal',
					to_user_id: from,
					data: { type: 'answer', sdp: peer.pc.localDescription }
				});
			} else if (sig.type === 'answer') {
				await peer.pc.setRemoteDescription(sig.sdp);
				for (const candidate of peer.pending) {
					await peer.pc.addIceCandidate(candidate).catch(() => {});
				}
				peer.pending = [];
			} else if (sig.type === 'ice') {
				if (peer.pc.remoteDescription) await peer.pc.addIceCandidate(sig.candidate).catch(() => {});
				else peer.pending.push(sig.candidate);
			}
		} catch (err) {
			// the other side may have disconnected while we were negotiating
		}
	}

	function closeVoicePeer(id) {
		const peer = state.voice.peers.get(id);
		if (!peer) return;
		try { peer.pc.close(); } catch {}
		if (peer.audio) {
			peer.audio.pause();
			peer.audio.srcObject = null;
			peer.audio.remove();
		}
		stopVoiceMeter(String(id));
		state.voice.peers.delete(id);
	}

	function startVoiceMeter(key, stream) {
		try {
			if (!state.voice.audioCtx) {
				const AC = window.AudioContext || window.webkitAudioContext;
				if (!AC) return;
				state.voice.audioCtx = new AC();
			}
			const ctx = state.voice.audioCtx;
			ctx.resume().catch(() => {});
			const source = ctx.createMediaStreamSource(stream);
			const analyser = ctx.createAnalyser();
			analyser.fftSize = 512;
			source.connect(analyser);
			state.voice.analysers.set(key, { source, analyser, data: new Uint8Array(analyser.fftSize) });
			if (!state.voice.meterTimer) {
				state.voice.meterTimer = setInterval(updateVoiceSpeaking, 120);
			}
		} catch {}
	}

	function stopVoiceMeter(key) {
		const entry = state.voice.analysers.get(key);
		if (!entry) return;
		try { entry.source.disconnect(); } catch {}
		state.voice.analysers.delete(key);
	}

	function updateVoiceSpeaking() {
		const speaking = new Set();
		for (const [key, entry] of state.voice.analysers) {
			entry.analyser.getByteTimeDomainData(entry.data);
			let sum = 0;
			for (const v of entry.data) {
				const d = (v - 128) / 128;
				sum += d * d;
			}
			if (Math.sqrt(sum / entry.data.length) > 0.025) speaking.add(key);
		}
		state.voice.speaking = speaking;
		document.querySelectorAll('[data-voice-user]').forEach(el => {
			el.classList.toggle('speaking', speaking.has(el.dataset.voiceUser));
		});
	}

	function applyVoicePresence(data) {
		if (!data.channel_id) return;
		const participants = Array.isArray(data.participants) ? data.participants : [];
		if (participants.length) state.voiceRooms.set(data.channel_id, participants);
		else state.voiceRooms.delete(data.channel_id);
		renderSidebar();
		if (state.active?.kind === 'voice' && state.active.voiceChannelId === data.channel_id) renderMain();
	}

	function handleVoiceJoined(data) {
		if (!data || data.channel_id !== state.voice.channelId) return;
		state.voice.status = 'joined';
		for (const p of data.peers || []) {
			voicePeer(p, true);
		}
		renderSidebar();
		if (state.active?.kind === 'voice') renderMain();
	}

	function handleVoicePeerJoined(data) {
		if (!data || !data.participant) return;
		if (state.voice.status === 'idle' || data.channel_id !== state.voice.channelId) return;
		voicePeer(data.participant, false);
	}

	function handleVoicePeerLeft(data) {
		if (!data || !data.user_id) return;
		closeVoicePeer(data.user_id);
		if (state.voice.callConvId && state.voice.peers.size === 0 && state.dmCall.status === 'active') {
			toast('call ended, meow');
			leaveVoice(true);
			resetDMCall();
		}
	}

	function handleDMCallEvent(data) {
		switch (data.type) {
			case 'dm_call_incoming': {
				if (state.dmCall.status !== 'idle') {
					sendVoice({ type: 'dm_call_decline', conversation_id: data.conversation_id });
					return;
				}
				const from = data.from;
				if (!from) return;
				state.dmCall.conversationId = data.conversation_id;
				state.dmCall.user = from;
				state.dmCall.status = 'incoming';
				const m = showModal({
					title: 'Incoming call',
					subtitle: displayName(from),
					body: h('div', { class: 'incoming-call' },
						avatar(from, 64),
						h('p', {}, 'wants to call you :3')
					),
					actions: [
						{ label: 'Decline', onClick: () => { m.close(); declineDMCall(); } },
						{ label: 'Accept', class: 'primary', onClick: () => { m.close(); acceptDMCall(); } }
					]
				});
				state.dmCall.incomingModal = m;
				renderMain();
				break;
			}
			case 'dm_call_accepted': {
				if (state.dmCall.status !== 'ringing' || state.dmCall.conversationId !== data.conversation_id) return;
				if (data.user) state.dmCall.user = data.user;
				if (state.dmCall.ringTimer) clearTimeout(state.dmCall.ringTimer);
				state.dmCall.status = 'active';
				state.dmCall.startedAt = Date.now();
				startCallTimer();
				connectVoice({ callConvId: data.conversation_id });
				renderMain();
				break;
			}
			case 'dm_call_declined':
				toast('call declined, meow');
				resetDMCall();
				break;
			case 'dm_call_cancelled':
				toast('call cancelled');
				resetDMCall();
				break;
			case 'dm_call_failed':
				toast(data.reason || 'could not start the call');
				resetDMCall();
				break;
		}
	}

	function handleVoiceEvent(data) {
		if (data.type.startsWith('dm_call_')) {
			handleDMCallEvent(data);
			return;
		}
		switch (data.type) {
			case 'voice_joined':
				handleVoiceJoined(data);
				break;
			case 'voice_peer_joined':
				handleVoicePeerJoined(data);
				break;
			case 'voice_peer_left':
				handleVoicePeerLeft(data);
				break;
			case 'voice_signal':
				handleVoiceSignal(data);
				break;
			case 'voice_presence':
				applyVoicePresence(data);
				break;
			case 'voice_left':
				cleanupVoice();
				renderSidebar();
				if (state.active?.kind === 'voice') renderMain();
				break;
			case 'voice_error':
				cleanupVoice();
				renderSidebar();
				if (state.active?.kind === 'voice') renderMain();
				toast(data.error || 'could not join voice');
				break;
		}
	}

	function connectWS() {
		if (state.ws) return;
		const proto = location.protocol === 'https:' ? 'wss' : 'ws';
		let ws;
		try {
			ws = new WebSocket(`${proto}://${location.host}/ws`);
		} catch {
			return;
		}
		state.ws = ws;
		ws.addEventListener('open', () => { state.wsDelay = 1000; });
		ws.addEventListener('message', ev => {
			let data;
			try { data = JSON.parse(ev.data); } catch { return; }
			handleWS(data);
		});
		ws.addEventListener('close', () => {
			state.ws = null;
			if (state.voice.channelId) {
				cleanupVoice();
				renderSidebar();
				if (state.active?.kind === 'voice') renderMain();
				toast('voice disconnected, meow');
			}
			if (state.dmCall.status !== 'idle') resetDMCall();
			if (state.booted) {
				const delay = state.wsDelay;
				state.wsDelay = Math.min(state.wsDelay * 1.5, 10000);
				state.wsTimer = setTimeout(connectWS, delay);
			}
		});
		ws.addEventListener('error', () => {
			try { ws.close(); } catch {}
		});
	}

	function handleWS(data) {
		if (!data || !data.type) return;
		if (data.type.startsWith('voice_') || data.type.startsWith('dm_call_')) {
			handleVoiceEvent(data);
			return;
		}
		if (data.type === 'profile_update') {
			handleProfileUpdate(data);
			return;
		}
		if (data.type === 'server_media') {
			const srv = findServer(data.server_id);
			if (srv) {
				srv.emojis = data.emojis || [];
				srv.stickers = data.stickers || [];
				if (activeServer()?.id === srv.id) renderMessages();
			}
			return;
		}
		if (data.type === 'report_new') {
			state.openReports += 1;
			if (canModeratePlatform()) toast('new report, meow', 'ok');
			if (!state.active && state.friendsTab === 'reports') renderMain();
			return;
		}
		if (data.type === 'platform_role') {
			state.myPlatformRole = data.role || 'user';
			toast('your platform role is now ' + (platformRoleLabel(state.myPlatformRole) || 'user'), 'ok');
			renderApp();
			return;
		}
		if (data.type === 'moderation') {
			if (data.action === 'warn') {
				toast(`warning from ${data.moderator}: ${data.reason || 'no reason given'}`, 'error');
			} else if (data.action === 'lift') {
				toast('your punishment was lifted :3', 'ok');
			} else if (data.action === 'suspend' || data.action === 'ban') {
				const when = data.permanent ? 'permanently' : 'until ' + new Date((data.until || 0) * 1000).toLocaleString();
				const m = showModal({
					title: data.action === 'ban' ? 'You are banned' : 'You are suspended',
					subtitle: 'by ' + (data.moderator || 'a moderator'),
					body: h('p', { class: 'modal-sub' }, when + (data.reason ? ' · ' + data.reason : '')),
					actions: [{ label: 'ok', class: 'primary', onClick: () => { m.close(); location.reload(); } }]
				});
			}
			return;
		}
		if (data.type === 'message') {
			const msg = data.message;
			if (!msg) return;
			const mine = state.me && msg.sender && msg.sender.id === state.me.id;
			const viewing = state.active && state.active.conversationId === msg.conversation_id;
			if (!mine && (!viewing || document.hidden || !document.hasFocus())) {
				playNotificationSound();
			}
			if (state.active && state.active.conversationId === msg.conversation_id) {
				addMessage(msg);
			} else {
				state.unread.set(msg.conversation_id, (state.unread.get(msg.conversation_id) || 0) + 1);
				const dm = state.dms.find(d => d.conversation_id === msg.conversation_id);
				if (dm) {
					dm.last_at = msg.created_at;
					state.dms.sort((a, b) => (b.last_at || 0) - (a.last_at || 0));
				}
				renderSidebar();
				renderRail();
			}
			return;
		}
		if (data.type === 'message_edit') {
			if (state.active && state.active.conversationId === data.conversation_id) {
				applyEditedMessage(data.message);
			}
			return;
		}
		if (data.type === 'message_delete') {
			if (state.active && state.active.conversationId === data.conversation_id) {
				removeMessage(data.message_id);
			}
			return;
		}
		if (data.type === 'reaction') {
			if (state.active && state.active.conversationId === data.conversation_id) {
				const msg = state.messages.find(m => m.id === data.message_id);
				if (msg) {
					const arr = msg.reactions || [];
					const existing = arr.find(r => r.emoji === data.emoji);
					const me = data.user_id === state.me.id ? !!data.added : (existing ? !!existing.me : false);
					if (data.count > 0) {
						if (existing) {
							existing.count = data.count;
							existing.me = me;
						} else {
							arr.push({ emoji: data.emoji, count: data.count, me });
							msg.reactions = arr;
						}
					} else {
						msg.reactions = arr.filter(r => r.emoji !== data.emoji);
					}
					renderMessages();
				}
			}
			return;
		}
		if (data.type === 'message_pin') {
			if (state.active && state.active.conversationId === data.conversation_id) {
				const m = state.messages.find(x => x.id === data.message_id);
				if (m) {
					m.pinned = !!data.pinned;
					m.pinned_at = data.pinned_at || 0;
					renderMessages();
				}
			}
			return;
		}
		if (data.type === 'presence') {
			const status = data.status || (data.online ? 'online' : 'offline');
			if (data.online && status !== 'offline') {
				state.presence.set(data.user_id, status);
				if (data.mobile) state.mobile.add(data.user_id);
				else state.mobile.delete(data.user_id);
			} else {
				state.presence.delete(data.user_id);
				state.mobile.delete(data.user_id);
			}
			updatePresenceDom();
			return;
		}
		if (data.type === 'typing') {
			const conv = data.conversation_id;
			if (!conv) return;
			state.typing.set(conv, { username: data.username, until: Date.now() + 3500 });
			if (state.active && state.active.conversationId === conv) renderTyping();
			const existing = state.typingTimers.get(conv);
			if (existing) clearTimeout(existing);
			const t = setTimeout(() => {
				const entry = state.typing.get(conv);
				if (!entry || entry.until <= Date.now()) {
					state.typing.delete(conv);
					if (state.active && state.active.conversationId === conv) renderTyping();
				}
			}, 3600);
			state.typingTimers.set(conv, t);
		}
	}

	function updateUserEverywhere(u) {
		if (!u || !u.id) return;
		const merge = obj => {
			if (obj && obj.id === u.id) Object.assign(obj, u);
		};
		merge(state.me);
		state.friends.forEach(merge);
		state.requests.forEach(req => merge(req.from));
		state.dms.forEach(dm => merge(dm.user));
		for (const server of state.servers) (server.members || []).forEach(merge);
		state.messages.forEach(msg => merge(msg.sender));
		if (state.active && state.active.user) merge(state.active.user);
		for (const [key, value] of state.profileCache) {
			if (value && value.id === u.id) state.profileCache.delete(key);
		}
	}

	function refreshOpenProfiles(u, hasBanner, pronouns) {
		document.querySelectorAll(`[data-profile-avatar="${u.id}"] img`).forEach(img => {
			img.src = withMediaVersion(u.avatar_url, u.id);
		});
		document.querySelectorAll(`[data-profile-name="${u.id}"]`).forEach(el => {
			el.textContent = displayName(u);
			if (u.nameplate) el.style.color = u.nameplate;
		});
		document.querySelectorAll(`[data-profile-pronouns="${u.id}"]`).forEach(el => {
			if (pronouns === undefined) return;
			el.textContent = pronouns;
			el.classList.toggle('hidden', !pronouns);
		});
		document.querySelectorAll(`[data-profile-banner="${u.id}"]`).forEach(el => {
			el.style.backgroundImage = hasBanner ? `url(${withMediaVersion('/api/users/' + u.id + '/banner', u.id)})` : '';
		});
	}

	function handleProfileUpdate(data) {
		const u = data.user;
		if (!u || !u.id) return;
		state.profileVersions.set(u.id, data.version || Date.now());
		updateUserEverywhere(u);
		if (u.id === state.me.id) state.mySettings.nameplate = u.nameplate || '';
		refreshOpenProfiles(u, !!data.has_banner, data.pronouns);
		renderSidebar();
		renderMembers();
		if (!state.active) renderMain();
		else if (state.active.kind !== 'voice') renderMessages();
	}

	function updatePresenceDom() {
		document.querySelectorAll('[data-user-status]').forEach(el => {
			el.className = statusDotClass(statusFor(Number(el.dataset.userStatus)));
		});
		document.querySelectorAll('[data-friend-status]').forEach(el => {
			el.textContent = statusLabel(statusFor(Number(el.dataset.friendStatus)));
		});
		document.querySelectorAll('[data-user-mobile]').forEach(el => {
			el.classList.toggle('hidden', !state.mobile.has(Number(el.dataset.userMobile)));
		});
		renderMembers();
		if (state.active && state.active.kind === 'dm' && state.active.user) {
			const sub = document.querySelector('.chat-sub');
			if (sub) sub.textContent = statusLabel(statusFor(state.active.user.id));
		}
	}



	function parseHash() {
		const hash = location.hash || '#/friends';
		let m = hash.match(/^#\/dm\/(\d+)$/);
		if (m) return { type: 'dm', id: Number(m[1]) };
		m = hash.match(/^#\/channel\/(\d+)$/);
		if (m) return { type: 'channel', id: Number(m[1]) };
		m = hash.match(/^#\/voice\/(\d+)$/);
		if (m) return { type: 'voice', id: Number(m[1]) };
		m = hash.match(/^#\/user\/(\d+)$/);
		if (m) return { type: 'user', id: Number(m[1]) };
		m = hash.match(/^#\/invite\/([A-Za-z0-9]+)$/);
		if (m) return { type: 'invite', code: m[1].toUpperCase() };
		return { type: 'friends' };
	}

	async function handleRoute() {
		if (!state.booted) return;
		const route = parseHash();
		if (route.type === 'invite') {
			await joinInvite(route.code);
			return;
		}
		if (route.type === 'dm') {
			if (state.active && state.active.kind === 'dm' && state.active.conversationId === route.id) return;
			const dm = state.dms.find(d => d.conversation_id === route.id);
			if (!dm) { goHome(); return; }
			openConversation({ kind: 'dm', conversationId: dm.conversation_id, user: dm.user, name: dm.user.username });
			return;
		}
		if (route.type === 'user') {
			openProfile(route.id);
			return;
		}
		if (route.type === 'voice') {
			const found = findVoiceChannel(route.id);
			if (!found) { goHome(); return; }
			if (state.active?.kind === 'voice' && state.active.voiceChannelId === route.id) return;
			openVoiceChannel(found.channel, found.server);
			return;
		}
		if (route.type === 'channel') {
			if (state.active && state.active.kind === 'channel' && state.active.conversationId === route.id) return;
			const found = findChannel(route.id);
			if (!found) { goHome(); return; }
			if (found.channel.kind === 'voice') {
				openVoiceChannel(found.channel, found.server);
				return;
			}
			openConversation({
				kind: 'channel',
				conversationId: found.channel.conversation_id,
				name: found.channel.name,
				topic: found.channel.topic,
				serverId: found.server.id,
				serverName: found.server.name
			});
			return;
		}
		if (state.active) {
			state.active = null;
			state.messages = [];
			state.messageIds.clear();
		}
		renderApp();
	}

	async function joinInvite(code) {
		if (state.joiningInvite) return;
		state.joiningInvite = true;
		try {
			const res = await api('/api/invites/' + encodeURIComponent(code), { method: 'POST' });
			toast('Joined server', 'ok');
			await refreshBootstrap();
			const srv = findServer(res.server_id);
			if (srv) openServer(srv);
			else goHome();
		} catch (err) {
			toast(err.message || 'could not join server');
			goHome();
		} finally {
			state.joiningInvite = false;
		}
	}



	window.addEventListener('hashchange', () => { handleRoute(); });
	window.addEventListener('popstate', () => { handleRoute(); });

	boot();
})();
