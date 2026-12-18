'use strict';
// One error type for every layer: callers branch on kind and code, and only the CLI maps a kind
// to an exit status.

const KINDS = new Set(['invalid', 'not_found', 'conflict', 'unavailable', 'internal']);

class AppError extends Error {
  constructor(kind, code, message, options) {
    if (!KINDS.has(kind)) throw new TypeError(`unknown error kind: ${kind}`);
    super(message, options);
    this.name = 'AppError';
    this.kind = kind;
    this.code = code;
  }
}

const fail = (kind, code, message) => new AppError(kind, code, message);
const wrap = (cause, kind, code, message) => new AppError(kind, code, message, { cause });

module.exports = { AppError, fail, wrap };
