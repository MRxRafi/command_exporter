# Go Command Exporter for Prometheus

Este es un exportador de Prometheus altamente flexible escrito en Go que permite ejecutar comandos del sistema operativo (Linux) de forma periódica y exponer sus resultados como métricas. Está diseñado específicamente para entornos donde se requiere monitoreo de scripts personalizados, estados de servicios o salidas de herramientas de línea de comandos sin tener que escribir un exportador dedicado para cada tarea.

## 🚀 Características

- **Ejecución Paralela:** Todos los comandos definidos se ejecutan simultáneamente durante cada petición de Prometheus para minimizar la latencia del scrapeo.
- **Configuración Dinámica:** Define perfiles de monitoreo mediante un archivo YAML sencillo y declarativo.
- **Múltiples Modos de Parseo:**
  - `exit_code`: Transforma el estado de salida del comando en una métrica binaria (1 para éxito/0, 0 para error).
  - `regex`: Extrae valores numéricos específicos de la salida estándar usando grupos de captura.
  - `raw`: Convierte la salida directa del comando a un valor flotante.
- **Resiliencia:** Implementa timeouts por comando para evitar que procesos colgados bloqueen el exportador.
- **Unchecked Collector:** Arquitectura flexible que permite usar el mismo nombre de métrica con diferentes etiquetas sin causar panics en la aplicación.

## 📋 Requisitos

- **Entorno:** Linux (Probado en RedHat/CentOS).
- **Compilación:** Go 1.21 o superior.
- **Dependencias:**
  - `github.com/prometheus/client_golang`
  - `gopkg.in/yaml.v3`

## ⚙️ Configuración (`config.yaml`)

El exportador utiliza un archivo YAML para definir el servidor y los perfiles de comandos.

```yaml
server:
  port: 9119
  metrics_path: "/metrics"

profiles:
  - name: "check_disk_usage"
    description: "Porcentaje de uso del disco en root"
    command: "df"
    args: ["/", "--output=pcent"]
    metric_name: "system_disk_usage_percent"
    metric_type: "gauge"
    timeout: "2s"
    output_parsing:
      type: "regex"
      regex: '(\d+)%'
    labels:
      mount: "root"

  - name: "check_service_status"
    description: "Estado del servicio (1=running, 0=stopped)"
    command: "systemctl"
    args: ["is-active", "ssh"]
    metric_name: "service_ssh_active"
    metric_type: "gauge"
    timeout: "1s"
    output_parsing:
      type: "exit_code"
```

## 🛠️ Instalación y Uso

### 1. Clonar y Compilar
```bash
# Navegar al directorio del proyecto
cd command-exporter

# Sincronizar dependencias
go mod tidy

# Compilar el binario
go build -o command-exporter main.go
```

### 2. Ejecutar
```bash
./command-exporter -config config.yaml
```

### 3. Verificar Métricas
Puedes verificar que el exportador está funcionando correctamente haciendo una petición al endpoint de métricas:
```bash
curl http://localhost:9119/metrics
```

## ⚠️ Seguridad

Este exportador ejecuta comandos con los privilegios del usuario que lanza el binario.
- **NUNCA** ejecutes este exportador como usuario `root`.
- Asegúrate de que el archivo de configuración YAML tenga permisos de escritura restringidos para evitar inyección de comandos.

## 📄 Licencia
Este proyecto se distribuye bajo la licencia MIT.
