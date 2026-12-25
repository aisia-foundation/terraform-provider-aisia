---
page_title: "Guide d'implémentation Terraform"
description: |-
  Déployer et gérer AISIA avec Terraform — provider + modules registry.
---

<!-- TF-DOCS-ENRICH:09_publications -->
> Guide de la version **v6.14.54**. Provider et modules sont publiés sur le [registre public](https://registry.terraform.io/namespaces/aisia-foundation), Google Cloud compris.

# Guide d'implémentation Terraform AISIA

Ce guide couvre le parcours complet : **déployer** la plateforme (modules) puis **gérer** la configuration (provider).

## Documentation complémentaire

| Ressource | Lien |
|-----------|------|
| Documentation produit | [aisia.fr/docs](https://aisia.fr/docs) |
| Référence API | [aisia.fr/docs/api](https://aisia.fr/docs/api) |
| Provider registry | [registry.terraform.io/.../aisia](https://registry.terraform.io/providers/aisia-foundation/aisia/latest/docs) |
| Modules registry | [registry.terraform.io/namespaces/aisia-foundation](https://registry.terraform.io/namespaces/aisia-foundation) |

## Architecture IaC

```mermaid
flowchart TB
  subgraph deploy["1 — Déployer AISIA"]
    M1[terraform-aws-aisia / azure / google / ovh / scaleway]
    M2[terraform-aisia-cluster ou terraform-aisia-swarm]
    M1 --> M2
  end
  subgraph manage["2 — Gérer la plateforme"]
    P[provider aisia]
    P --> O[aisia_organization]
    P --> U[aisia_user]
    P --> K[aisia_api_key]
    P --> DS[data sources catalogue]
  end
  deploy --> manage
```

## Étape 1 — Déployer sur Kubernetes (module cœur)

```terraform
terraform {
  required_providers {
    aisia = {
      source  = "aisia-foundation/aisia"
      version = "~> 6.14"
    }
  }
}

module "aisia" {
  source  = "aisia-foundation/cluster/aisia"
  version = "~> 6.14"

  image_tag          = "v6.14.54"
  domain             = "client.example.com"
  tier               = "saas"
  enable_autoscaling = true
  enable_tls         = true
}
```

## Étape 2 — Configurer le provider

```terraform
provider "aisia" {
  endpoint = "https://api.aisia.fr"
  # token via variable d'environnement AISIA_TOKEN (recommandé)
}

resource "aisia_organization" "acme" {
  name          = "ACME Corp"
  slug          = "acme"
  contract_type = "saas"
}

resource "aisia_api_key" "automation" {
  name   = "terraform-ci"
  org_id = aisia_organization.acme.id
}
```

## Étape 3 — Lire les catalogues (data sources)

```terraform
data "aisia_providers" "cloud" {}
data "aisia_local_models" "edge" {}

locals {
  providers = jsondecode(data.aisia_providers.cloud.json)
  models    = jsondecode(data.aisia_local_models.edge.json)
}
```

## Étape 4 — Déploiement cloud managé (optionnel)

```terraform
module "aisia_gcp" {
  source  = "aisia-foundation/aisia/google"
  version = "~> 6.14"

  project_id  = var.gcp_project
  region      = "europe-west9"
  image_tag   = "v6.14.54"
  domain      = "aisia.client.example.com"
  runtime_kind = "k8s"
}
```

## Bonnes pratiques

1. **Secrets** : `AISIA_TOKEN` en variable d'environnement, jamais en clair dans le state.
2. **Version couplée** : provider `~> 6.14` aligné sur la plateforme **v6.14.54**.
3. **Data sources catalogue** : toujours `jsondecode(...json)` — schéma API évolutif.
4. **Resources générées** : préférer `body = jsonencode({...})` si attributs typés absents.

## Documentation AISIA

- [aisia.fr/docs](https://aisia.fr/docs)
- [aisia.fr/docs/api](https://aisia.fr/docs/api)
- [Index provider](../index.md)
