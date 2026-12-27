import GLib from 'gi://GLib';

const HERE = GLib.path_get_dirname(GLib.filename_from_uri(import.meta.url)[0]);

/** Where the yap-man program is. It comes with the extension; see cmd/yap-man for what it does. */
export const PROGRAM = GLib.canonicalize_filename('../bin/yap-man', HERE);
