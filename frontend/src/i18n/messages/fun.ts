// Texts of the small extras: sounds, confetti, the game (`fun.<...>`).
// vue-i18n treats { } @ | $ as syntax: never write them outside of {param} placeholders (pass such text as a parameter).
import { defineMessages } from '../schema'

export const fun = defineMessages({
  en: {
    play: 'Play while waiting',
    label: 'Packet jump. Space jumps over a firewall, P pauses, Escape closes the game.',
    start: 'You are a packet. Press Space or click to jump over the firewalls.',
    over: 'Packet dropped after {points}. Press Space to send another one.',
    points: 'Distance: {points}, best: {best}',
    back: 'The connection is back. The game is paused.',
    toTerminal: 'Back to the terminal',
    close: 'Close',
    settings: {
      title: 'Sounds and small extras',
      soundConnected: 'Sound when a server is connected',
      soundFailed: 'Sound when a connection fails or is lost',
      volume: 'Volume',
      test: 'Try it',
      confetti: 'Confetti when a connection succeeds after several failures',
      game: 'Offer a small game while waiting to reconnect',
    },
  },
  ru: {
    play: 'Поиграть, пока ждём',
    label: 'Прыжки пакета. Пробел: прыжок через файрвол, P: пауза, Escape: закрыть игру.',
    start: 'Вы пакет. Нажмите пробел или щёлкните, чтобы прыгать через файрволы.',
    over: 'Пакет потерян, пройдено {points}. Нажмите пробел, чтобы отправить новый.',
    points: 'Пройдено: {points}, рекорд: {best}',
    back: 'Соединение восстановлено. Игра на паузе.',
    toTerminal: 'К терминалу',
    close: 'Закрыть',
    settings: {
      title: 'Звуки и мелочи',
      soundConnected: 'Звук при подключении к серверу',
      soundFailed: 'Звук при сбое или потере соединения',
      volume: 'Громкость',
      test: 'Проверить',
      confetti: 'Конфетти, когда соединение удалось после нескольких неудач',
      game: 'Предлагать маленькую игру во время ожидания переподключения',
    },
  },
})
