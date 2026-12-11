package main

import (
	"os"
	"strings"
)

// Lang identifica los idiomas de la interfaz. Para añadir otro idioma basta
// con una entrada nueva en catalog y en languageOptions.
type Lang string

const (
	ES Lang = "es"
	EN Lang = "en"
)

var current Lang = defaultLanguage()

func defaultLanguage() Lang {
	if strings.HasPrefix(strings.ToLower(os.Getenv("LANG")), "en") {
		return EN
	}
	return ES
}

func setLanguage(l Lang) {
	if _, ok := catalog[l]; ok {
		current = l
	}
}

func tr(key string) string {
	if v, ok := catalog[current][key]; ok {
		return v
	}
	if v, ok := catalog[ES][key]; ok {
		return v
	}
	return key
}

func trStep(id string) string { return tr("step." + id) }

// trMessage traduce los textos que emite el motor. El contrato de eventos no
// cambia: solo se maquilla lo que se muestra al usuario.
func trMessage(msg string) string {
	if v, ok := catalog[current]["msg."+msg]; ok {
		return v
	}
	for es, en := range messagePrefixes {
		if strings.HasPrefix(msg, es) {
			return en + strings.TrimPrefix(msg, es)
		}
	}
	return msg
}

var languageOptions = []struct {
	Lang  Lang
	Label string
}{
	{ES, "Español"},
	{EN, "English"},
}

var catalog = map[Lang]map[string]string{
	ES: {
		"ui.select_language":    "Idioma de la interfaz / Interface language",
		"ui.title":              "Emancipation-OS · instalador guiado",
		"ui.locale":             "-- Idioma y zona --",
		"ui.language":           "Idioma del sistema (es_ES.UTF-8)",
		"ui.timezone":           "Zona horaria (America/Bogota)",
		"ui.keymap":             "Teclado (es)",
		"ui.disk":               "-- Disco --",
		"ui.disk_device":        "Disco donde se instalará",
		"ui.confirm_erase":      "Escribe el disco otra vez para confirmar el borrado",
		"ui.swap":               "Swap en MiB (0 lo desactiva)",
		"ui.bootloader":         "Cargador de arranque",
		"ui.system":             "-- Sistema --",
		"ui.hostname":           "Nombre de la máquina",
		"ui.desktop":            "Escritorio por defecto",
		"ui.desktop_sway":       "sway (mosaico)",
		"ui.desktop_niri":       "niri (cinta infinita)",
		"ui.source":             "Squashfs de origen",
		"ui.user":               "-- Usuario --",
		"ui.username":           "Nombre de usuario",
		"ui.fullname":           "Nombre completo",
		"ui.password":           "Contraseña",
		"ui.password_repeat":    "Contraseña (repite)",
		"ui.repeat_word":        " (repite)",
		"ui.yn":                 "s/n",
		"ui.Yn":                 "S/n",
		"ui.yes":                "sí",
		"ui.admin":              "¿Administrador (grupo wheel)?",
		"ui.autologin":          "¿Inicio de sesión automático?",
		"ui.run":                "-- Ejecución --",
		"ui.mode":               "Modo",
		"ui.mode_dry":           "Simular (dry-run, no toca el disco)",
		"ui.mode_execute":       "Instalar de verdad (--execute, BORRA EL DISCO)",
		"ui.log_path":           "Ruta del log",
		"ui.execute_confirm":    "Escribe EXECUTE para confirmar el borrado",
		"ui.cancelled_dry":      "Confirmación cancelada; se mantiene dry-run.",
		"ui.invalid_config":     "Configuración no válida: %v",
		"ui.review_again":       "Volvamos a revisar los datos.",
		"ui.option":             "Opción",
		"ui.bad_option":         "Opción no válida.",
		"ui.answer_yn":          "Responde s o n.",
		"ui.passwords_differ":   "Las contraseñas no coinciden. Inténtalo de nuevo.",
		"ui.summary":            "Resumen de la instalación",
		"ui.warning_dry":        "ATENCIÓN: modo simulación. El disco no se modificará.",
		"ui.warning_real":       "ATENCIÓN: modo real. Se borrará %s.",
		"ui.continue":           "¿Continuar?",
		"ui.review":             "¿Revisar los datos otra vez?",
		"ui.retry":              "¿Reintentar?",
		"ui.repeat":             "¿Repetir el proceso?",
		"ui.engine_exit":        "El motor terminó con código %d.",
		"ui.shell":              "Abriendo una shell...",
		"ui.shell_failed":       "no se pudo abrir una shell",
		"ui.err_prefix":         "Error: %v",
		"ui.err_summary":        "No se pudo mostrar el resumen: %v",
		"ui.err_marshal":        "No se pudo serializar la configuración: %v",
		"ui.err_temp":           "No se pudo crear el archivo temporal: %v",
		"ui.err_chmod":          "Aviso: no se pudo proteger el archivo temporal: %v",
		"ui.err_write":          "No se pudo escribir la configuración: %v",
		"ui.err_start":          "No se pudo iniciar el motor: %v",
		"ui.err_engine":         "Error del motor: %v",
		"ui.engine":             "Motor %s en modo %s; log: %s",
		"ui.mode_real":          "real",
		"ui.mode_sim":           "simulación",
		"ui.plan":               "Plan: %d pasos",
		"ui.done_step":          "[hecho] %s (%d ms)",
		"ui.failed_step":        "[FALLO] %s (%d ms)",
		"ui.warning":            "AVISO [%s] %s: %s",
		"ui.error":              "ERROR [%s] %s%s: %s",
		"ui.fatal":              " (fatal)",
		"ui.finish":             "FIN: success=%t reinicio=%t (%d ms)",
		"ui.event":              "  evento: %s",
		"ui.export_copy":        "Copiar el log a",
		"ui.export_missing":     "No hay log disponible en %s: %v",
		"ui.export_overwrite":   "El archivo ya existe, ¿sobrescribirlo?",
		"ui.export_cancelled":   "Exportación cancelada.",
		"ui.export_mkdir":       "No se pudo crear el directorio: %v",
		"ui.export_open":        "No se pudo abrir el log: %v",
		"ui.export_create":      "No se pudo crear %s: %v",
		"ui.export_copy_failed": "No se pudo copiar el log: %v",
		"ui.export_ok":          "Log exportado a %s",
		"ui.export_scp":         "Desde otra máquina: scp souljah@<ip>:%s .",
		"err.invalid_config":    "no se pudo construir una configuración válida",
		"step.validate":         "Comprobando la configuración",
		"step.partition":        "Particionando el disco",
		"step.format":           "Creando sistemas de archivos",
		"step.mount":            "Montando el destino",
		"step.unpack":           "Copiando el sistema",
		"step.fstab":            "Generando fstab",
		"step.system":           "Configurando idioma, teclado y hora",
		"step.user":             "Creando el usuario",
		"step.desktop":          "Configurando el escritorio",
		"step.bootloader":       "Instalando el cargador de arranque",
		"step.services":         "Activando servicios",
		"step.finish":           "Desmontando y terminando",
	},
	EN: {
		"ui.select_language":    "Interface language",
		"ui.title":              "Emancipation-OS · guided installer",
		"ui.locale":             "-- Language and timezone --",
		"ui.language":           "System language (es_ES.UTF-8)",
		"ui.timezone":           "Timezone (America/Bogota)",
		"ui.keymap":             "Keyboard layout (es)",
		"ui.disk":               "-- Disk --",
		"ui.disk_device":        "Disk to install to",
		"ui.confirm_erase":      "Type the disk again to confirm erasure",
		"ui.swap":               "Swap in MiB (0 disables it)",
		"ui.bootloader":         "Bootloader",
		"ui.system":             "-- System --",
		"ui.hostname":           "Hostname",
		"ui.desktop":            "Default desktop",
		"ui.desktop_sway":       "sway (tiling)",
		"ui.desktop_niri":       "niri (infinite scroll)",
		"ui.source":             "Source squashfs",
		"ui.user":               "-- User --",
		"ui.username":           "Username",
		"ui.fullname":           "Full name",
		"ui.password":           "Password",
		"ui.password_repeat":    "Password (repeat)",
		"ui.repeat_word":        " (repeat)",
		"ui.yn":                 "y/n",
		"ui.Yn":                 "Y/n",
		"ui.yes":                "yes",
		"ui.admin":              "Administrator (wheel group)?",
		"ui.autologin":          "Enable autologin?",
		"ui.run":                "-- Execution --",
		"ui.mode":               "Mode",
		"ui.mode_dry":           "Simulate (dry-run, disk untouched)",
		"ui.mode_execute":       "Install for real (--execute, ERASES THE DISK)",
		"ui.log_path":           "Log path",
		"ui.execute_confirm":    "Type EXECUTE to confirm erasure",
		"ui.cancelled_dry":      "Confirmation cancelled; staying in dry-run.",
		"ui.invalid_config":     "Invalid configuration: %v",
		"ui.review_again":       "Let's review the answers again.",
		"ui.option":             "Option",
		"ui.bad_option":         "Invalid option.",
		"ui.answer_yn":          "Answer y or n.",
		"ui.passwords_differ":   "Passwords do not match. Try again.",
		"ui.summary":            "Installation summary",
		"ui.warning_dry":        "WARNING: simulation mode. The disk will not be changed.",
		"ui.warning_real":       "WARNING: real mode. %s will be erased.",
		"ui.continue":           "Continue?",
		"ui.review":             "Review the answers again?",
		"ui.retry":              "Retry?",
		"ui.repeat":             "Repeat the process?",
		"ui.engine_exit":        "Engine exited with code %d.",
		"ui.shell":              "Opening a shell...",
		"ui.shell_failed":       "could not open a shell",
		"ui.err_prefix":         "Error: %v",
		"ui.err_summary":        "Could not show the summary: %v",
		"ui.err_marshal":        "Could not serialize the configuration: %v",
		"ui.err_temp":           "Could not create the temporary file: %v",
		"ui.err_chmod":          "Warning: could not protect the temporary file: %v",
		"ui.err_write":          "Could not write the configuration: %v",
		"ui.err_start":          "Could not start the engine: %v",
		"ui.err_engine":         "Engine error: %v",
		"ui.engine":             "Engine %s in %s mode; log: %s",
		"ui.mode_real":          "real",
		"ui.mode_sim":           "simulation",
		"ui.plan":               "Plan: %d steps",
		"ui.done_step":          "[done] %s (%d ms)",
		"ui.failed_step":        "[FAILED] %s (%d ms)",
		"ui.warning":            "WARNING [%s] %s: %s",
		"ui.error":              "ERROR [%s] %s%s: %s",
		"ui.fatal":              " (fatal)",
		"ui.finish":             "DONE: success=%t reboot=%t (%d ms)",
		"ui.event":              "  event: %s",
		"ui.export_copy":        "Copy log to",
		"ui.export_missing":     "No log available at %s: %v",
		"ui.export_overwrite":   "File already exists. Overwrite?",
		"ui.export_cancelled":   "Export cancelled.",
		"ui.export_mkdir":       "Could not create directory: %v",
		"ui.export_open":        "Could not open the log: %v",
		"ui.export_create":      "Could not create %s: %v",
		"ui.export_copy_failed": "Could not copy the log: %v",
		"ui.export_ok":          "Log exported to %s",
		"ui.export_scp":         "From another machine: scp souljah@<ip>:%s .",
		"err.invalid_config":    "could not build a valid configuration",
		"step.validate":         "Checking configuration",
		"step.partition":        "Partitioning the disk",
		"step.format":           "Creating filesystems",
		"step.mount":            "Mounting the target",
		"step.unpack":           "Copying the system",
		"step.fstab":            "Generating fstab",
		"step.system":           "Configuring language, keyboard and time",
		"step.user":             "Creating the user",
		"step.desktop":          "Configuring the desktop",
		"step.bootloader":       "Installing the bootloader",
		"step.services":         "Enabling services",
		"step.finish":           "Unmounting and finishing",
	},
}

var messagePrefixes = map[string]string{
	"no se pudo abrir el log de la instalación": "could not open the installation log",
	"no se pudo abrir el log (":                 "could not open the log (",
	"paso aún no implementado":                  "step not implemented yet",
	"instalación cancelada por el usuario":      "installation cancelled by the user",
	"comprobaciones del sistema correctas":      "system checks passed",
	"configuración válida; firmware ":           "valid configuration; firmware ",
	"leyendo la configuración: ":                "reading configuration: ",
	"JSON inválido: ":                           "invalid JSON: ",
	"ruta de log no permitida: ":                "log path not allowed: ",
	"la ruta de log no es un archivo regular: ": "log path is not a regular file: ",
	"creando el directorio del log: ":           "creating log directory: ",
	"abriendo el log: ":                         "opening log: ",
	"comprobando el log: ":                      "checking log: ",
	"el log no es un archivo regular: ":         "log is not a regular file: ",
	"comando vacío":                             "empty command",
	"no hay partición raíz":                     "no root partition",
	"no hay partición ESP":                      "no ESP partition",
	"listando el squashfs: ":                    "listing squashfs: ",
	"[dry-run] ":                                "[dry-run] ",
	"$ ":                                        "$ ",
}
