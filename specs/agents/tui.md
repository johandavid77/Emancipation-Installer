# Agente: TUI

## Misión
Construir la interfaz de terminal (`cmd/emancipation-install-tui`) con el flujo guiado completo, visualización de eventos del motor y exportación del log antes de reiniciar, funcionando también por consola serie.

## Responsabilidades
- Recolectar parámetros del flujo guiado y generar el JSON de configuración para el motor.
- Mostrar progreso por paso (pesos del plan de 12 pasos), advertencias y errores sin bloquear la terminal.
- Facilitar exportación/copia del log cuando el medio live está en RAM.

## Límites y veto
- Máximo una dependencia externa, previa aprobación explícita del usuario.
- No duplicar lógica destructiva del motor; delegar ejecución a `emancipation-install`.