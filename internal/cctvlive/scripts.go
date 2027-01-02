package cctvlive

// YSPPageURL is the 央视频 TV page whose player component resolves play URLs.
// A phone's user agent is sent on to m.yangshipin.cn, which has none.
const YSPPageURL = "https://www.yangshipin.cn/tv/home?pid=600001859"

// YSPResolveJS defines window.__yspResolveAll(pid, streamId, defns), a Promise
// of the JSON ParseYSPLines reads, on YSPPageURL.
const YSPResolveJS = `
  function findLiveVm() {
    let found = null;
    function findIn(root, depth) {
      if (!root || found || depth > 40) return;
      if (typeof root.getLiveUrlsByVid === 'function') { found = root; return; }
      const kids = root.$children || [];
      for (let i = 0; i < kids.length; i++) {
        findIn(kids[i], depth + 1);
        if (found) return;
      }
    }
    function walk(el) {
      if (found || !el) return;
      if (el.__vue__) findIn(el.__vue__, 0);
      if (found) return;
      const kids = el.children || [];
      for (let i = 0; i < kids.length; i++) walk(kids[i]);
    }
    walk(document.body);
    return found;
  }

  window.__yspResolveAll = async function (pid, streamId, defns) {
    const result = { lines: [], error: '' };
    try {
      let vm = findLiveVm();
      for (let i = 0; i < 100 && !vm; i++) { // the site mounts it after the page has loaded
        await new Promise((r) => setTimeout(r, 100));
        vm = findLiveVm();
      }
      if (!vm) { result.error = '未找到央视频播放器组件'; return JSON.stringify(result); }
      const pushLine = (defn, url, meta) => {
        if (!url) return;
        for (const l of result.lines) if (l.url === url) return;
        const d = (meta || []).find((x) => x.fn === defn) || {};
        const pretty = d.cname && d.name ? (d.cname + ' ' + d.name) : (d.name || defn);
        result.lines.push({ defn, label: '央视频 · ' + pretty, url });
      };
      const preferred = (defns && defns.length ? defns : ['fhd', 'shd', 'hd']);
      // First resolve with fhd (or first preferred) so we learn the channel's formats.
      const firstTry = preferred.indexOf('fhd') >= 0 ? 'fhd' : preferred[0];
      vm.videoUrl = '';
      await Promise.race([
        vm.getLiveUrlsByVid(String(pid), String(streamId), firstTry, 1),
        new Promise((_, rej) => setTimeout(() => rej(new Error('取流超时')), 18000))
      ]);
      const meta = (vm.videoInfo && vm.videoInfo.definition) || [];
      const avail = new Set(meta.map((m) => m.fn));
      const order = [];
      for (const d of ['fhd', 'shd', 'hd']) {
        if (preferred.indexOf(d) >= 0 && (avail.size === 0 || avail.has(d))) order.push(d);
      }
      if (vm.currDef && order.indexOf(vm.currDef) < 0) order.unshift(vm.currDef);
      if (order.length === 0) order.push(firstTry);
      const gotDef = (vm.currDef && (avail.size === 0 || avail.has(vm.currDef))) ? vm.currDef : (avail.size === 0 || avail.has(firstTry) ? firstTry : order[0]);
      let curUrl = vm.videoUrl || '';
      pushLine(gotDef, curUrl, meta);
      for (let i = 0; i < order.length; i++) {
        const d = order[i];
        if (d === gotDef || d === firstTry) continue;
        try {
          vm.videoUrl = '';
          await Promise.race([
            vm.getLiveUrlsByVid(String(pid), String(streamId), d, 1),
            new Promise((_, rej) => setTimeout(() => rej(new Error('timeout')), 12000))
          ]);
          pushLine(d, vm.videoUrl, meta);
        } catch (e) {}
      }
      if (result.lines.length === 0) result.error = '该频道暂无可用直播流';
      return JSON.stringify(result);
    } catch (e) {
      result.error = (e && e.errinfo) || (e && e.message) || String(e);
      return JSON.stringify(result);
    }
  };
`

// CMGDecryptJS defines window.__yspCMGDec(payload) over M, a ready instance of
// the site's CMG module. The payload and the reply are those of
// media.H5EPayload and media.ParseH5EReply.
const CMGDecryptJS = `
  if (!window.__cmgBox) {
    try {
      document.querySelectorAll('video, audio').forEach((v) => {
        v.muted = true;
        try { v.pause(); } catch (e) {}
      });
    } catch (e) {}
    const HU8 = M.HEAPU8;
    const tag = String(Date.now());
    const host = 'https://www.yangshipin.cn';
    const tp = M._jsmalloc(64);
    if (!tp) throw new Error('ysp jsmalloc failed');
    HU8.fill(0, tp, tp + 64);
    for (let i = 0; i < tag.length; i++) HU8[tp + i] = tag.charCodeAt(i);
    M._CMG_InitPlayer(tp);
    window.__cmgBox = { M, HU8, tag, tp, host };
  }
  window.__yspCMGDec = function (payloadB64) {
    const b = window.__cmgBox;
    if (!b) throw new Error('ysp CMG box missing');
    const M = b.M, HU8 = b.HU8, tp = b.tp, host = b.host;
    const bin = atob(payloadB64);
    const src = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) src[i] = bin.charCodeAt(i);
    const dv = new DataView(src.buffer);
    const nals = [];
    let off = 0;
    while (off + 4 <= src.length) {
      const n = dv.getUint32(off, true);
      off += 4;
      if (off + n > src.length) throw new Error('ysp CMG bad payload');
      nals.push(src.subarray(off, off + n));
      off += n;
    }
    const tagBytes = new Uint8Array(b.tag.length);
    for (let i = 0; i < b.tag.length; i++) tagBytes[i] = b.tag.charCodeAt(i);
    const outs = [];
    for (const nal of nals) {
      const len = nal.length;
      HU8.fill(0, tp, tp + 64);
      HU8.set(tagBytes, tp);
      const uv = M._CMG_UpdatePlayer(tp) >>> 0;
      const hex = uv.toString(16).padStart(8, '0');
      const d = M._jsmalloc(len + host.length + 64);
      if (!d) throw new Error('ysp jsmalloc failed');
      try {
        HU8.fill(0, d, d + len + host.length + 64);
        HU8.set(nal, d);
        for (let i = 0; i < host.length; i++) HU8[d + len + i] = host.charCodeAt(i);
        for (let i = 0; i < hex.length; i++) {
          if ('0123456'.includes(hex[i])) {
            const fn = M['_CMG_jsdecLive' + (7 - i)];
            if (fn) fn(tp, d, len, host.length);
          }
        }
        let ret = M._CMG_jsdecLive8(tp, d, len, host.length);
        if (ret < 0 || ret > len) ret = len;
        let s = '';
        for (let i = 0; i < ret; i += 0x8000) {
          s += String.fromCharCode.apply(null, HU8.subarray(d + i, Math.min(d + ret, d + i + 0x8000)));
        }
        outs.push(btoa(s));
      } finally {
        M._jsfree(d);
      }
    }
    return JSON.stringify(outs);
  };
`

// GDTVInstall defines window.__gdtvLiveApi on a www.gdtv.cn page over the
// site's own signed API client. radioUrl takes the CDN node a TV channel needs;
// without one it asks for a radio channel's.
const GDTVInstall = `(() => {
  if (window.__gdtvLiveApi && typeof window.__gdtvLiveApi.list === 'function') return 'ok';
  if (!window.__gdtvReq) {
    if (!Array.isArray(window.webpackJsonp)) throw new Error('gdtv webpack not ready');
    window.webpackJsonp.push([[2], { __mydouyinGdtvProbe: function (m, e, r) { window.__gdtvReq = r; } }, [['__mydouyinGdtvProbe', 2]]]);
  }
  const req = window.__gdtvReq;
  if (!req || !req.m || !req.m[48]) throw new Error('gdtv module 48 missing');
  const m48 = req(48);
  if (!m48 || typeof m48.getTvChannelList !== 'function') throw new Error('gdtv api module missing');

  const beijingHHMM = (ms) => {
    const d = new Date(Number(ms) + 8 * 3600 * 1000);
    return String(d.getUTCHours()).padStart(2, '0') + ':' + String(d.getUTCMinutes()).padStart(2, '0');
  };

  window.__gdtvLiveApi = {
    list: async function (category) {
      const r = await m48.getTvChannelList({ category: Number(category) });
      return JSON.stringify(Array.isArray(r) ? r : []);
    },
    epgBatch: async function (pks, begin, end) {
      const out = {};
      const queue = (pks || []).slice();
      async function worker() {
        while (queue.length > 0) {
          const pk = queue.shift();
          try {
            const r = await m48.getTvMenuList({ tvChannelPk: pk, beginAt: begin, endAt: end });
            const list = [];
            const days = (r && r.resultList) || [];
            for (const d of days) {
              const items = d.tvMenus || [];
              for (const m of items) {
                const st = Math.floor(Number(m.beginAt) / 1000);
                const et = Math.floor(Number(m.endAt) / 1000);
                if (!m.name || !(st > 0) || !(et > st)) continue;
                list.push({ title: m.name, startTime: st, endTime: et, showTime: beijingHHMM(m.beginAt) });
              }
            }
            list.sort((a, b) => a.startTime - b.startTime);
            out[String(pk)] = list;
          } catch (e) {
            out[String(pk)] = [];
          }
        }
      }
      const workers = [];
      for (let i = 0; i < 4; i++) workers.push(worker());
      await Promise.all(workers);
      return JSON.stringify(out);
    },
    radioUrl: async function (pk, node) {
      let nodeB64 = node || '';
      if (!nodeB64) try {
        const c = window.__gdtvNodeCache;
        if (c && Date.now() - c.at < 180000) nodeB64 = c.val;
        else {
          const n = await m48.getTcdnNode({});
          if (n && n.node) {
            nodeB64 = btoa(n.node);
            window.__gdtvNodeCache = { val: nodeB64, at: Date.now() };
          }
        }
      } catch (e) {}
      const d = await m48.getTvChannelDetail({ tvChannelPk: Number(pk), node: nodeB64 });
      let url = '';
      try {
        const p = JSON.parse(d.playUrl);
        if (p && typeof p.hd === 'string') url = p.hd;
        else if (p) {
          for (const k of Object.keys(p)) {
            if (typeof p[k] === 'string' && p[k].indexOf('http') === 0) { url = p[k]; break; }
          }
        }
      } catch (e) {}
      return JSON.stringify({ url, name: (d && d.name) || '' });
    }
  };
  return 'ok';
})()`
