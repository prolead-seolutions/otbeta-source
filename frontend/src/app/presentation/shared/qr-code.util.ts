/**
 * Minimal, zero-dependency ISO/IEC 18004 QR Code SVG generator (Byte mode, EC Level M, Versions 1–10).
 * Keeps TOTP otpauth:// secrets 100% local in the browser without external QR API calls.
 */

interface VersionSpec {
  version: number;
  size: number;
  dataBytes: number;
  ecBytesPerBlock: number;
  blocks: number;
  alignment: number[];
}

// Version 1..10 EC Level M specs (single-group or uniform blocks for simplicity and reliability)
const VERSION_SPECS: VersionSpec[] = [
  { version: 1, size: 21, dataBytes: 16, ecBytesPerBlock: 10, blocks: 1, alignment: [] },
  { version: 2, size: 25, dataBytes: 28, ecBytesPerBlock: 16, blocks: 1, alignment: [6, 18] },
  { version: 3, size: 29, dataBytes: 44, ecBytesPerBlock: 26, blocks: 1, alignment: [6, 22] },
  { version: 4, size: 33, dataBytes: 64, ecBytesPerBlock: 18, blocks: 2, alignment: [6, 26] },
  { version: 5, size: 37, dataBytes: 86, ecBytesPerBlock: 24, blocks: 2, alignment: [6, 30] },
  { version: 6, size: 41, dataBytes: 108, ecBytesPerBlock: 16, blocks: 4, alignment: [6, 34] },
  { version: 7, size: 45, dataBytes: 124, ecBytesPerBlock: 18, blocks: 4, alignment: [6, 22, 38] },
  { version: 8, size: 49, dataBytes: 154, ecBytesPerBlock: 22, blocks: 4, alignment: [6, 24, 42] },
  { version: 9, size: 53, dataBytes: 182, ecBytesPerBlock: 22, blocks: 5, alignment: [6, 26, 46] }
];

const GF_EXP = new Uint8Array(512);
const GF_LOG = new Uint8Array(256);
(() => {
  let x = 1;
  for (let i = 0; i < 255; i++) {
    GF_EXP[i] = x;
    GF_LOG[x] = i;
    x <<= 1;
    if (x & 0x100) {
      x ^= 0x11d;
    }
  }
  for (let i = 255; i < 512; i++) {
    GF_EXP[i] = GF_EXP[i - 255];
  }
})();

function gfMul(a: number, b: number): number {
  if (a === 0 || b === 0) return 0;
  return GF_EXP[GF_LOG[a] + GF_LOG[b]];
}

function rsGeneratorPoly(degree: number): Uint8Array {
  let poly = new Uint8Array([1]);
  for (let i = 0; i < degree; i++) {
    const next = new Uint8Array(poly.length + 1);
    const factor = GF_EXP[i];
    for (let j = 0; j < poly.length; j++) {
      next[j] ^= poly[j];
      next[j + 1] ^= gfMul(poly[j], factor);
    }
    poly = next;
  }
  return poly;
}

function rsComputeECC(data: Uint8Array, ecLen: number): Uint8Array {
  const gen = rsGeneratorPoly(ecLen);
  const res = new Uint8Array(ecLen);
  for (let i = 0; i < data.length; i++) {
    const factor = data[i] ^ res[0];
    res.copyWithin(0, 1);
    res[ecLen - 1] = 0;
    for (let j = 0; j < ecLen; j++) {
      res[j] ^= gfMul(gen[j + 1], factor);
    }
  }
  return res;
}

function encodeByteMode(text: string): { spec: VersionSpec; codewords: Uint8Array } {
  const utf8 = new TextEncoder().encode(text);
  // Byte mode overhead: 4 bits mode + 8 bits length + 4 bits terminator = 2 bytes max
  const spec = VERSION_SPECS.find((s) => utf8.length + 2 <= s.dataBytes);
  if (!spec) {
    throw new Error('QR payload exceeds supported length');
  }

  const bits: number[] = [];
  const pushBits = (val: number, len: number) => {
    for (let i = len - 1; i >= 0; i--) {
      bits.push((val >> i) & 1);
    }
  };

  pushBits(0b0100, 4); // Byte mode
  pushBits(utf8.length, 8);
  for (const b of utf8) {
    pushBits(b, 8);
  }
  const maxBits = spec.dataBytes * 8;
  pushBits(0, Math.min(4, maxBits - bits.length));
  while (bits.length % 8 !== 0) bits.push(0);

  const data = new Uint8Array(spec.dataBytes);
  for (let i = 0; i < bits.length / 8; i++) {
    let byte = 0;
    for (let j = 0; j < 8; j++) {
      byte = (byte << 1) | bits[i * 8 + j];
    }
    data[i] = byte;
  }
  const padBytes = [0xec, 0x11];
  for (let i = bits.length / 8, p = 0; i < spec.dataBytes; i++, p++) {
    data[i] = padBytes[p & 1];
  }

  // Split into blocks and interleave data + ECC
  const shortBlockCount = spec.blocks - (spec.dataBytes % spec.blocks);
  const shortBlockLen = Math.floor(spec.dataBytes / spec.blocks);
  const dataBlocks: Uint8Array[] = [];
  const ecBlocks: Uint8Array[] = [];
  let offset = 0;
  for (let b = 0; b < spec.blocks; b++) {
    const len = shortBlockLen + (b < shortBlockCount ? 0 : 1);
    const slice = data.slice(offset, offset + len);
    offset += len;
    dataBlocks.push(slice);
    ecBlocks.push(rsComputeECC(slice, spec.ecBytesPerBlock));
  }

  const out: number[] = [];
  const maxDataLen = Math.max(...dataBlocks.map((b) => b.length));
  for (let i = 0; i < maxDataLen; i++) {
    for (const blk of dataBlocks) {
      if (i < blk.length) out.push(blk[i]);
    }
  }
  for (let i = 0; i < spec.ecBytesPerBlock; i++) {
    for (const blk of ecBlocks) {
      out.push(blk[i]);
    }
  }
  return { spec, codewords: new Uint8Array(out) };
}

function buildMatrix(spec: VersionSpec, codewords: Uint8Array): number[][] {
  const n = spec.size;
  const grid: number[][] = Array.from({ length: n }, () => Array(n).fill(-1));
  const isFunc: boolean[][] = Array.from({ length: n }, () => Array(n).fill(false));

  const setFunc = (r: number, c: number, val: number) => {
    if (r >= 0 && r < n && c >= 0 && c < n) {
      grid[r][c] = val;
      isFunc[r][c] = true;
    }
  };

  const drawFinder = (r0: number, c0: number) => {
    for (let dr = -1; dr <= 7; dr++) {
      for (let dc = -1; dc <= 7; dc++) {
        const r = r0 + dr;
        const c = c0 + dc;
        if (r < 0 || r >= n || c < 0 || c >= n) continue;
        const inOuter = dr >= 0 && dr <= 6 && dc >= 0 && dc <= 6;
        const isBorder = dr === 0 || dr === 6 || dc === 0 || dc === 6;
        const isCenter = dr >= 2 && dr <= 4 && dc >= 2 && dc <= 4;
        setFunc(r, c, inOuter && (isBorder || isCenter) ? 1 : 0);
      }
    }
  };

  drawFinder(0, 0);
  drawFinder(0, n - 7);
  drawFinder(n - 7, 0);

  for (let i = 8; i < n - 8; i++) {
    setFunc(6, i, i % 2 === 0 ? 1 : 0);
    setFunc(i, 6, i % 2 === 0 ? 1 : 0);
  }
  setFunc(n - 8, 8, 1); // Dark module

  // Alignment patterns
  const pos = spec.alignment;
  for (const r0 of pos) {
    for (const c0 of pos) {
      if (isFunc[r0][c0]) continue;
      for (let dr = -2; dr <= 2; dr++) {
        for (let dc = -2; dc <= 2; dc++) {
          const onEdge = Math.abs(dr) === 2 || Math.abs(dc) === 2 || (dr === 0 && dc === 0);
          setFunc(r0 + dr, c0 + dc, onEdge ? 1 : 0);
        }
      }
    }
  }

  // Reserve format info cells
  for (let i = 0; i < 9; i++) {
    if (!isFunc[8][i]) setFunc(8, i, 0);
    if (!isFunc[i][8]) setFunc(i, 8, 0);
  }
  for (let i = n - 8; i < n; i++) {
    if (!isFunc[8][i]) setFunc(8, i, 0);
    if (!isFunc[i][8]) setFunc(i, 8, 0);
  }

  // Reserve version info for version >= 7
  if (spec.version >= 7) {
    let rem = spec.version;
    for (let i = 0; i < 12; i++) {
      rem = (rem << 1) ^ ((rem >> 11) * 0x1f25);
    }
    const verBits = (spec.version << 12) | rem;
    for (let i = 0; i < 18; i++) {
      const bit = (verBits >> i) & 1;
      const a = n - 11 + (i % 3);
      const b = Math.floor(i / 3);
      setFunc(a, b, bit);
      setFunc(b, a, bit);
    }
  }

  // Place data bits in zigzag
  let bitIdx = 0;
  const totalBits = codewords.length * 8;
  let upward = true;
  for (let col = n - 1; col >= 1; col -= 2) {
    if (col === 6) col--;
    for (let step = 0; step < n; step++) {
      const row = upward ? n - 1 - step : step;
      for (let dc = 0; dc < 2; dc++) {
        const c = col - dc;
        if (isFunc[row][c]) continue;
        const bit = bitIdx < totalBits ? (codewords[bitIdx >> 3] >> (7 - (bitIdx & 7))) & 1 : 0;
        grid[row][c] = bit;
        bitIdx++;
      }
    }
    upward = !upward;
  }

  // Evaluate mask 0..7 and pick lowest penalty
  const masks: ((r: number, c: number) => boolean)[] = [
    (r, c) => (r + c) % 2 === 0,
    (r) => r % 2 === 0,
    (_, c) => c % 3 === 0,
    (r, c) => (r + c) % 3 === 0,
    (r, c) => (Math.floor(r / 2) + Math.floor(c / 3)) % 2 === 0,
    (r, c) => ((r * c) % 2) + ((r * c) % 3) === 0,
    (r, c) => (((r * c) % 2) + ((r * c) % 3)) % 2 === 0,
    (r, c) => (((r + c) % 2) + ((r * c) % 3)) % 2 === 0
  ];

  const applyFormat = (m: number[][], maskId: number) => {
    // EC Level M = 00
    const data5 = (0b00 << 3) | maskId;
    let rem = data5;
    for (let i = 0; i < 10; i++) {
      rem = (rem << 1) ^ ((rem >> 9) * 0x537);
    }
    const fmt = ((data5 << 10) | rem) ^ 0x5412;
    for (let i = 0; i <= 5; i++) m[8][i] = (fmt >> i) & 1;
    m[8][7] = (fmt >> 6) & 1;
    m[8][8] = (fmt >> 7) & 1;
    m[7][8] = (fmt >> 8) & 1;
    for (let i = 9; i < 15; i++) m[14 - i][8] = (fmt >> i) & 1;

    for (let i = 0; i < 8; i++) m[8][n - 1 - i] = (fmt >> i) & 1;
    for (let i = 8; i < 15; i++) m[n - 15 + i][8] = (fmt >> i) & 1;
    m[n - 8][8] = 1;
  };

  let bestMask = 0;
  let bestScore = Infinity;
  let bestGrid = grid;

  for (let maskId = 0; maskId < 8; maskId++) {
    const candidate = grid.map((row) => row.slice());
    const fn = masks[maskId];
    for (let r = 0; r < n; r++) {
      for (let c = 0; c < n; c++) {
        if (!isFunc[r][c] && fn(r, c)) {
          candidate[r][c] ^= 1;
        }
      }
    }
    applyFormat(candidate, maskId);
    const score = computePenalty(candidate);
    if (score < bestScore) {
      bestScore = score;
      bestMask = maskId;
      bestGrid = candidate;
    }
  }
  void bestMask;
  return bestGrid;
}

function computePenalty(m: number[][]): number {
  const n = m.length;
  let penalty = 0;
  for (let r = 0; r < n; r++) {
    let runColor = m[r][0];
    let runLen = 1;
    for (let c = 1; c < n; c++) {
      if (m[r][c] === runColor) {
        runLen++;
      } else {
        if (runLen >= 5) penalty += 3 + (runLen - 5);
        runColor = m[r][c];
        runLen = 1;
      }
    }
    if (runLen >= 5) penalty += 3 + (runLen - 5);
  }
  for (let c = 0; c < n; c++) {
    let runColor = m[0][c];
    let runLen = 1;
    for (let r = 1; r < n; r++) {
      if (m[r][c] === runColor) {
        runLen++;
      } else {
        if (runLen >= 5) penalty += 3 + (runLen - 5);
        runColor = m[r][c];
        runLen = 1;
      }
    }
    if (runLen >= 5) penalty += 3 + (runLen - 5);
  }
  return penalty;
}

/**
 * Generates a self-contained SVG data URI (`data:image/svg+xml;utf8,...`) for a QR code.
 */
export function generateQrCodeDataUrl(payload: string): string {
  const { spec, codewords } = encodeByteMode(payload);
  const matrix = buildMatrix(spec, codewords);
  const quiet = 4;
  const total = matrix.length + quiet * 2;
  const parts: string[] = [
    `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${total} ${total}" width="180" height="180" shape-rendering="crispEdges">`,
    `<rect width="${total}" height="${total}" fill="#ffffff"/>`,
    '<path fill="#0f172a" d="'
  ];
  for (let r = 0; r < matrix.length; r++) {
    for (let c = 0; c < matrix.length; c++) {
      if (matrix[r][c] === 1) {
        parts.push(`M${c + quiet},${r + quiet}h1v1h-1z`);
      }
    }
  }
  parts.push('"/></svg>');
  return 'data:image/svg+xml;utf8,' + encodeURIComponent(parts.join(''));
}
