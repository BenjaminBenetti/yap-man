import {ChoiceRow} from './choiceRow.js';

/** The rows to choose a model with, and how it works. */
export class ModelRows {
    /**
     * @param {Gio.Settings} settings - the extension's settings
     * @param {string} name - what the names of the settings begin with
     */
    constructor(settings, name) {
        this._models = [];
        this._model = new ChoiceRow(settings, `${name}-model`, {title: 'Model'});
        this._effort = new ChoiceRow(settings, `${name}-effort`, {
            title: 'Effort', subtitle: 'How hard it thinks. Less is faster.',
        });
        this._speed = new ChoiceRow(settings, `${name}-speed`, {
            title: 'Speed', subtitle: 'Faster uses up more of what your plan has. Not every model has every speed.',
        });
        this._model.connect('notify::selected', () => this._offerForModel());
    }

    /**
     * @returns {ChoiceRow[]} the rows, from top to bottom
     */
    get all() {
        return [this._model, this._effort, this._speed];
    }

    /**
     * @param {object[]} models - the models to choose from; see internal/openaimodels
     * @param {string} [fallback] - the ID of the one to choose if none is chosen yet
     */
    offer(models, fallback) {
        this._models = models;
        this._model.offer(models, fallback);
        this._offerForModel();
    }

    /** Offers what the chosen model can do. */
    _offerForModel() {
        const model = this._models[this._model.selected];
        this._effort.offer(model?.efforts ?? [], model?.effort);
        this._speed.offer(model?.speeds ?? []);
    }
}
