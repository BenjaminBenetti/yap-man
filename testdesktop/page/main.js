import {Connection} from './connection.js';
import {Keyboard} from './keyboard.js';
import {Microphone} from './microphone.js';
import {Screen} from './screen.js';
import {Speakers} from './speakers.js';

const element = id => document.getElementById(id);
const status = element('status');

const screen = new Screen(element('screen'));
const desktop = new Connection('/screen', {
    onOpen: () => { status.textContent = 'Connected'; },
    onClose: () => { status.textContent = 'Waiting for the desktop…'; },
    onMessage: async picture => {
        await screen.draw(picture);
        desktop.send({type: 'drawn'});
    },
});
screen.connectMouse(desktop);
const keyboard = new Keyboard(desktop);

const microphoneButton = element('microphone');
const microphone = new Microphone(level => {
    element('level').style.transform = `scaleX(${Math.min(1, level * 6)})`;
});

/** Turns the microphone on or off, and shows which. */
async function toggleMicrophone() {
    try {
        if (microphone.isOn)
            microphone.stop();
        else
            await microphone.start();
    } catch (error) {
        microphone.stop();
        status.textContent = `No microphone: ${error.message}`;
    }
    microphoneButton.setAttribute('aria-pressed', microphone.isOn);
    microphoneButton.lastChild.textContent = `Microphone: ${microphone.isOn ? 'on' : 'off'}`;
}

const speakersButton = element('speakers');
const speakers = new Speakers();

/** Turns the sound of the desktop on or off, and shows which. */
function toggleSpeakers() {
    if (speakers.isOn)
        speakers.stop();
    else
        speakers.start();
    speakersButton.setAttribute('aria-pressed', speakers.isOn);
    speakersButton.textContent = `Sound: ${speakers.isOn ? 'on' : 'off'}`;
}

/** Fills the screen, and asks for the keys that the real desktop would keep, such as Super. */
async function fullScreen() {
    await document.querySelector('main').requestFullscreen();
    await navigator.keyboard?.lock?.();
}

// The buttons leave the keyboard with the desktop.
for (const button of document.querySelectorAll('button'))
    button.addEventListener('mousedown', event => event.preventDefault());
microphoneButton.addEventListener('click', toggleMicrophone);
speakersButton.addEventListener('click', toggleSpeakers);
element('hands-free').addEventListener('click', () => keyboard.press('MetaLeft', 'Space'));
element('control').addEventListener('click', () => keyboard.press('ShiftLeft', 'MetaLeft', 'Space'));
element('full-screen').addEventListener('click', fullScreen);
element('screen').focus();
