# Agente: GUI

## Misión
Elaborar prototipos comparables para las opciones A, B y C antes de elegir y construir la interfaz gráfica definitiva (`cmd/emancipation-install-gui`) sobre el motor.

## Opciones a prototipar
- Opción A: C + `cairo` + `pango` + Wayland (alineada con `Emancipation-Shell`).
- Opción B: GTK4 + `libadwaita` + PyGObject con `cage` en modo kiosco.
- Opción C: Interfaz web servida por el motor y mostrada en Firefox (`/opt/firefox`).

## Límites y veto
- No iniciar trabajo de GUI antes de cerrar el Hito 1 (instalación completa por CLI con arranque verificado).
- Evaluar coste en memoria, dependencias en rootfs y experiencia visual antes de la decisión del usuario.
