/**
 * How the settings window asks for new keys. It is a program of its own, and GNOME acts on
 * many keys before a program sees them. So GNOME itself has to read them.
 *
 *   settings window ── Change('edit-shortcut') ──► extension: asks for keys
 *                   ◄──────── the setting ────────
 */
export const BUS_NAME = 'org.gnome.Shell';
export const BUS_PATH = '/org/gnome/Shell/Extensions/YapMan';
export const BUS_INTERFACE = 'org.gnome.Shell.Extensions.YapMan.Shortcuts';

/** What there is on the bus. */
export const BUS_XML = `
<node>
  <interface name="${BUS_INTERFACE}">
    <method name="Change">
      <arg type="s" name="shortcut" direction="in"/>
    </method>
  </interface>
</node>`;
