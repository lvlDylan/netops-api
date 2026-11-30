# NetOps API - Documentation de l'API

Cette API permet de diffuser en temps réel (via WebSocket) et de consulter à la demande (via REST) l'état, les métriques fines et les moyennes horaires des machines supervisées.

- **Base URL HTTP :** `http://<server-host>:8080`
- **Base URL WebSocket :** `ws://<server-host>:8080`
- **Format des données :** `JSON`
- **Champs temporels :** Format ISO 8601 / RFC 3339 (ex: `2026-11-30T19:12:23.2613398Z`)

---

## Format des Erreurs

Toutes les erreurs HTTP renvoyées par l'API partagent la même structure JSON :

```json
{
  "error": "Message explicatif de l'erreur",
  "code": "400"
}
```

---

## Sommaire des Endpoints

### WebSocket (Flux Temps Réel)

| Protocole | Endpoint | Direction | Description |
| :--- | :--- | :--- | :--- |
| `WS` | `/ws/dashboard` | Serveur $\rightarrow$ Client | Flux temps réel en lecture seule pour le dashboard (connexions, déconnexions, nouveaux rapports) |

### REST (Consultation)

| Méthode | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/health` | Vérifie l'état de l'API et la connexion à la base de données |
| `GET` | `/api/devices` | Liste les machines enregistrées (filtrable via `?online=true` ou `?online=false`) |
| `GET` | `/api/devices/{id}` | Récupère les détails d'une machine spécifique par son ID |
| `GET` | `/api/reports` | Liste l'ensemble des rapports de métriques fines enregistrés |
| `GET` | `/api/reports/{device_id}` | Liste l'historique récent des rapports fins d'une machine spécifique |
| `GET` | `/api/reports/averages` | Liste l'ensemble des moyennes horaires enregistrées |
| `GET` | `/api/reports/averages/{device_id}` | Liste l'historique des moyennes horaires d'une machine spécifique |

---

## Protocole WebSocket — Dashboard (`/ws/dashboard`)

Cet endpoint permet au frontend (dashboard) de s'abonner en lecture seule aux événements système en temps réel sans avoir à interroger périodiquement les routes REST.

- **URL :** `ws://<server-host>:8080/ws/dashboard`
- **Direction du flux :** Serveur $\rightarrow$ Client (lecture seule)

### Format de l'Enveloppe JSON

Chaque événement poussé par le serveur respecte la structure suivante :

```json
{
  "type": "<device_online | device_offline | new_report>",
  "payload": { ... }
}
```

### Événements diffusés

#### 1. Machine connectée (`type: "device_online"`)

Diffusé lorsqu'une machine supervisée passe en ligne.

```json
{
  "type": "device_online",
  "payload": {
    "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
    "hostname": "arch-dylan",
    "os": "linux",
    "platform": "Arch Linux",
    "arch": "amd64",
    "ip_address": "192.168.1.186",
    "agent_version": "0.1.2-ALPHA"
  }
}
```

#### 2. Machine déconnectée (`type: "device_offline"`)

Diffusé lorsqu'une machine supervisée passe hors ligne.

```json
{
  "type": "device_offline",
  "payload": {
    "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
    "last_seen_at": "2026-11-30T19:18:10.000000Z"
  }
}
```

#### 3. Nouveau rapport de métriques (`type: "new_report"`)

Diffusé à chaque réception d'un nouveau rapport de métriques. La structure du `payload` est identique aux objets retournés par les endpoints REST `/api/reports`.

```json
{
  "type": "new_report",
  "payload": {
    "id": 42,
    "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
    "send_at": "2026-11-30T19:15:00.123456Z",
    "uptime_seconds": 3600,
    "metrics": {
      "cpu": {
        "usage_percent": 36.2,
        "cores": 6
      },
      "memory": {
        "usage_percent": 44.5,
        "used_bytes": 7430332416,
        "total_bytes": 16684941312
      },
      "disk": [
        {
          "mount_point": "/",
          "usage_percent": 40.9,
          "used_bytes": 32577327104,
          "total_bytes": 83955867648
        }
      ]
    }
  }
}
```

---

## Détails des Endpoints REST

### 1. Healthcheck

Vérifie que l'API est fonctionnelle et que la connexion à la base de données MariaDB est active.

- **URL :** `/health`
- **Méthode :** `GET`

#### Réponses :

- **`200 OK`** : API et base de données opérationnelles
  ```json
  {
    "status": "ok"
  }
  ```

- **`503 Service Unavailable`** : Problème de connexion avec la base de données
  ```json
  {
    "status": "ko"
  }
  ```

---

### 2. Lister les machines (`Devices`)

Récupère la liste des machines enregistrées en base, avec possibilité de filtrer selon leur statut de connexion.

- **URL :** `/api/devices`
- **Méthode :** `GET`

#### Paramètres de requête (Query Params) :

- `online` *(boolean, optionnel)* : Filtre les machines selon leur état de connexion (`true` / `1` pour les machines en ligne, `false` / `0` pour les machines hors ligne). Omis par défaut (retourne toutes les machines).

#### Réponses :

- **`200 OK`** :
  ```json
  [
    {
      "id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
      "hostname": "arch-dylan",
      "os": "linux",
      "platform": "Arch Linux",
      "arch": "amd64",
      "cpu_cores": 6,
      "ip_address": "192.168.1.186",
      "agent_version": "0.1.2-ALPHA",
      "is_online": true,
      "last_seen_at": "2026-11-30T19:15:00.123456Z"
    }
  ]
  ```

- **`400 Bad Request`** : Valeur invalide pour le paramètre `online`.
  ```json
  {
    "error": "paramètre 'online' invalide (attendu : true ou false)",
    "code": "400"
  }
  ```

- **`503 Service Unavailable`** : Erreur lors de la récupération en base de données.

---

### 3. Récupérer une machine par son ID

- **URL :** `/api/devices/{id}`
- **Méthode :** `GET`

#### Paramètres d'URL :

- `id` *(string)* : L'UUID ou l'identifiant unique de la machine.

#### Réponses :

- **`200 OK`** :
  ```json
  {
    "id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
    "hostname": "arch-dylan",
    "os": "linux",
    "platform": "Arch Linux",
    "arch": "amd64",
    "cpu_cores": 6,
    "ip_address": "192.168.1.186",
    "agent_version": "0.1.2-ALPHA",
    "is_online": true,
    "last_seen_at": "2026-11-30T19:15:00.123456Z"
  }
  ```

- **`404 Not Found`** :
  ```json
  {
    "error": "machine introuvable",
    "code": "404"
  }
  ```

---

### 4. Lister tous les rapports fins (`Reports`)

Récupère l'ensemble des rapports de métriques fines enregistrés en base (triés par `send_at` décroissant). Utile pour initialiser les graphiques temps réel à l'ouverture du dashboard.

- **URL :** `/api/reports`
- **Méthode :** `GET`

#### Réponses :

- **`200 OK`** :
  ```json
  [
    {
      "id": 42,
      "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
      "send_at": "2026-11-30T19:15:00.123456Z",
      "uptime_seconds": 3600,
      "metrics": {
        "cpu": {
          "usage_percent": 36.2,
          "cores": 6
        },
        "memory": {
          "usage_percent": 44.5,
          "used_bytes": 7430332416,
          "total_bytes": 16684941312
        },
        "disk": [
          {
            "mount_point": "/",
            "usage_percent": 40.9,
            "used_bytes": 32577327104,
            "total_bytes": 83955867648
          }
        ]
      }
    }
  ]
  ```

---

### 5. Lister les rapports fins d'une machine spécifique

Récupère l'historique récent des rapports de métriques fines associés à une machine donnée.

- **URL :** `/api/reports/{device_id}`
- **Méthode :** `GET`

#### Paramètres d'URL :

- `device_id` *(string)* : L'UUID ou l'identifiant unique de la machine.

#### Réponses :

- **`200 OK`** :
  ```json
  [
    {
      "id": 42,
      "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
      "send_at": "2026-11-30T19:15:00.123456Z",
      "uptime_seconds": 3600,
      "metrics": {
        "cpu": {
          "usage_percent": 36.2,
          "cores": 6
        },
        "memory": {
          "usage_percent": 44.5,
          "used_bytes": 7430332416,
          "total_bytes": 16684941312
        },
        "disk": [
          {
            "mount_point": "/",
            "usage_percent": 40.9,
            "used_bytes": 32577327104,
            "total_bytes": 83955867648
          }
        ]
      }
    }
  ]
  ```

- **`404 Not Found`** :
  ```json
  {
    "error": "machine introuvable",
    "code": "404"
  }
  ```

---

### 6. Lister toutes les moyennes horaires (`Averages`)

Récupère l'ensemble des agrégations horaires (CPU, mémoire et partitions disque) calculées sur des fenêtres d'une heure.

- **URL :** `/api/averages`
- **Méthode :** `GET`

#### Réponses :

- **`200 OK`** :
  ```json
  [
    {
      "id": 12,
      "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
      "period_start": "2026-11-30T18:00:00Z",
      "mem_usage_percent": 43.8,
      "cpu_usage_percent": 31.4,
      "disks": [
        {
          "mountpoint": "/",
          "usage_percent": 40.9
        },
        {
          "mountpoint": "/home",
          "usage_percent": 46.9
        }
      ]
    }
  ]
  ```

---

### 7. Lister les moyennes horaires d'une machine spécifique

Récupère l'historique longue durée des moyennes horaires pour une machine donnée (trié par `period_start` décroissant).

- **URL :** `/api/averages/{device_id}`
- **Méthode :** `GET`

#### Paramètres d'URL :

- `device_id` *(string)* : L'UUID ou l'identifiant unique de la machine.

#### Réponses :

- **`200 OK`** :
  ```json
  [
    {
      "id": 12,
      "device_id": "98b61ed0-dad0-4ae6-8b04-a85d11620001",
      "period_start": "2026-11-30T18:00:00Z",
      "mem_usage_percent": 43.8,
      "cpu_usage_percent": 31.4,
      "disks": [
        {
          "mountpoint": "/",
          "usage_percent": 40.9
        },
        {
          "mountpoint": "/home",
          "usage_percent": 46.9
        }
      ]
    }
  ]
  ```

- **`404 Not Found`** :
  ```json
  {
    "error": "machine introuvable",
    "code": "404"
  }
  ```

---

## Exemples d'intégration

### Consommer l'API REST en PHP (cURL)

```php
// Récupérer uniquement les machines actuellement en ligne
$ch = curl_init('http://localhost:8080/api/devices?online=true');
curl_setopt($ch, CURLOPT_RETURNTRANSFER, true);
curl_setopt($ch, CURLOPT_HTTPHEADER, ['Accept: application/json']);

$response = curl_exec($ch);
$httpCode = curl_getinfo($ch, CURLINFO_HTTP_CODE);
curl_close($ch);

if ($httpCode === 200) {
    $devices = json_decode($response, true);
    foreach ($devices as $device) {
        echo "Machine en ligne : {$device['hostname']} ({$device['os']})\n";
    }
} else {
    echo "Erreur ($httpCode) : $response";
}
```

### S'abonner au flux temps réel en JavaScript (`/ws/dashboard`)

```javascript
const ws = new WebSocket('ws://localhost:8080/ws/dashboard');

ws.onmessage = (event) => {
  const message = JSON.parse(event.data);

  switch (message.type) {
    case 'device_online':
      console.log('Machine connectée :', message.payload);
      break;
    case 'device_offline':
      console.log('Machine déconnectée :', message.payload);
      break;
    case 'new_report':
      console.log('Nouvelles métriques :', message.payload);
      break;
  }
};
```