import Mtk from 'gi://Mtk';

/**
 * @param {object} cursor - where the focused app says its text cursor is: x, y, width and height
 * @returns {Mtk.Rectangle} where that is on the stage
 */
export function onStage(cursor) {
    const place = new Mtk.Rectangle({
        x: cursor.x, y: cursor.y, width: cursor.width, height: cursor.height,
    });
    return global.display.focus_window?.protocol_to_stage_rect(place) ?? place;
}
