package servicios

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/rdcarranza/s1-bot-telegram-go/src/nucleo/puertos"
)

var audioMu sync.Mutex

type ComandoOsServ struct {
}

func Servicios_ComandoOs() puertos.ComandoOS {
	return &ComandoOsServ{}
}

// EjecutarComando ejecuta un comando del sistema y devuelve la salida.
func (c *ComandoOsServ) EjecutarComando(comando string) (string, error) {
	out, err := exec.Command("sh", "-c", comando).Output()
	if err != nil {
		log.Println("error ComandoOsServ - EjecutarComando() - ", err)
		return "", err
	}
	return string(out), nil
}

func (c *ComandoOsServ) ReproducirOggCvlc(arch_ogg string) error {
	e := exec.Command("cvlc", "--intf", "dummy", "--volume", "384", "--play-and-exit", arch_ogg).Run()
	if e != nil {
		log.Println("error ComandoOsServ - ReproducirOggCvlc() - ", e)
		return e
	}
	return nil
}

func (c *ComandoOsServ) ReproducirOggFfplay(arch_ogg string) error {
	e := exec.Command("ffplay", "-nodisp", "-volume", "192", "-autoexit", arch_ogg).Run()
	if e != nil {
		log.Println("error ComandoOsServ - ReproducirOggFfplay() - ", e)
		return e
	}
	return nil
}

func (c *ComandoOsServ) LecturaTexto(texto string) error {
	fmt.Println("LecturaTexto(): texto -> ", texto)

	// Un mensaje a la vez, incluida su repetición
	audioMu.Lock()
	defer audioMu.Unlock() //defer pospone la llamada a una función hasta que termine la función que la contiene, ya sea por un return, por llegar al final o por un panic

	for _, frase := range []string{texto, "Repito - " + texto} {
		if e := reproducirVoz(frase); e != nil {
			log.Println("error ComandoOsServ - LecturaTexto() - ", e)
			return e
		}
	}
	return nil
}

func reproducirVoz(texto string) error {
	// Si algo se cuelga, se cierra a los 60 segundos
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel() //cancel() da por terminado el contexto antes de tiempo y libera su temporizador. En este caso se ejecutara al finalizar la funcion reproducirVoz().

	espeak := exec.CommandContext(ctx, "espeak", "-v", "es-la+m3",
		"-s", "100", "-a", "100", "-g", "10", "-p", "35", "--stdin", "--stdout")
	espeak.Stdin = strings.NewReader(texto)
	wav, e := espeak.Output()
	if e != nil {
		return fmt.Errorf("espeak: %w", e)
	}

	aplay := exec.CommandContext(ctx, "aplay", "-q")
	aplay.Stdin = bytes.NewReader(wav)
	if salida, e := aplay.CombinedOutput(); e != nil {
		return fmt.Errorf("aplay: %w: %s", e, salida)
	}
	return nil
}
