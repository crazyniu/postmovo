import type en from '../en/features';

// Feature page texts (`/features/<slug>`). `{free}`, `{price}` (a price with its currency sign:
// never type a number or a sign next to it) and `{name}` (the feature's name: Publier, Créer,
// Communauté, Statistiques, Collaborer) are filled in by the page; keep them as they are.
// App pages and tabs read as in the menus (Publier, Communauté, Statistiques, Accueil, Validation,
// File d’attente, Brouillons, Envoyées); roles are Admin, Éditeur, Approbateur, Lecteur.
const features: typeof en = {
	page: {
		cta: 'Commencer gratuitement',
		pricing: 'Voir les tarifs',
		note: 'Gratuit jusqu’à {free} canaux, puis {price} par canal et par mois',
		sectionsLabel: '{name} en détail',
		worksTitle: 'Canaux compatibles avec {name}',
		worksText:
			'Certains réseaux sont ouverts dès aujourd’hui. Les autres ouvriront à mesure que chaque réseau approuvera l’application PostMovo.',
		availableNow: 'Déjà disponibles',
		openingNext: 'Prochaines ouvertures',
		moreTitle: 'Et aussi dans PostMovo',
		moreText:
			'Un seul espace de travail pour vos idées, vos publications, vos commentaires, vos chiffres et votre équipe.',
		hub: {
			title: 'Un outil de gestion des réseaux sociaux, du début à la fin',
			lead: 'Rassemblez vos idées, programmez vos publications, répondez aux commentaires et lisez les chiffres dans un seul espace de travail : seul, en équipe ou avec un agent IA.',
			more: 'En savoir plus sur {name}'
		}
	},
	publish: {
		headline: 'Un calendrier pour vos réseaux sociaux, en glisser-déposer',
		lead: 'Planifiez la semaine sur un seul calendrier, donnez à chaque canal sa file d’attente et ses horaires de publication, et laissez PostMovo mettre chaque publication en ligne à l’heure prévue.',
		sections: [
			{
				title: 'Voyez toute la semaine avant la mise en ligne',
				body: 'Le calendrier propose des vues jour, semaine et mois. Dans les vues jour et semaine, faites glisser une publication programmée vers un nouvel horaire : elle se cale par pas de 15 minutes. Le nouvel horaire est enregistré dès que vous relâchez, et vous pouvez annuler.',
				points: [
					'Vues jour, semaine et mois',
					'Glissez une publication pour la déplacer',
					'Horaires calés par pas de 15 minutes'
				],
				aside: {
					label: 'Déplacer une publication',
					rows: [
						{
							text: 'Ouvrez la vue semaine'
						},
						{
							text: 'Faites glisser la publication vers un nouvel horaire'
						},
						{
							text: 'Relâchez : l’horaire est enregistré'
						}
					]
				}
			},
			{
				title: 'Une file d’attente pour chaque canal',
				body: 'Définissez des horaires de publication et un fuseau horaire pour chaque canal. Ajoutez une publication à la file d’attente : elle prend le prochain créneau libre de ce canal. Mettez une file d’attente en pause, et ses publications programmées attendent que vous la relanciez.',
				points: [
					'Des horaires de publication par canal',
					'Un fuseau horaire par canal',
					'Mise en pause et reprise d’une file d’attente'
				],
				aside: {
					label: 'Comment fonctionne une file d’attente',
					rows: [
						{
							text: 'Définissez les horaires de publication d’un canal'
						},
						{
							text: 'Ajoutez une publication à sa file d’attente'
						},
						{
							text: 'La publication prend le prochain créneau libre'
						}
					]
				}
			},
			{
				title: 'Une publication, une version par canal',
				body: 'Rédigez une publication une seule fois, puis ajustez le texte, les médias et les paramètres pour chaque canal. L’éditeur de publication vérifie les limites de longueur et de médias de chaque réseau avant la programmation.',
				points: [
					'Texte et médias propres à chaque canal',
					'Longueur et médias vérifiés avant la programmation',
					'Programmation du premier commentaire'
				],
				aside: {
					label: 'Une idée, trois versions',
					rows: [
						{
							text: 'YouTube',
							note: 'Un Short avec titre et description'
						},
						{
							text: 'Discord',
							note: 'Une annonce dans un salon'
						},
						{
							text: 'Telegram',
							note: 'Une publication dans un canal'
						}
					]
				}
			},
			{
				title: 'Sachez où en est chaque publication',
				body: 'La page Publier comporte un onglet par étape : vous savez toujours ce qui est programmé, ce qui est encore en cours de rédaction, ce qui attend une approbation et ce qui est déjà en ligne. Vous pouvez aussi supprimer une publication envoyée sur YouTube, Bluesky, Mastodon, WordPress et les autres réseaux qui le permettent, sans quitter PostMovo.',
				points: [
					'Onglets File d’attente, Brouillons, Approbations et Envoyées',
					'Une vue liste et une vue calendrier',
					'Supprimez du réseau une publication déjà envoyée'
				],
				aside: {
					label: 'Les onglets de Publier',
					rows: [
						{
							text: 'File d’attente',
							note: 'Programmées, prêtes à partir'
						},
						{
							text: 'Brouillons',
							note: 'Encore en cours de rédaction'
						},
						{
							text: 'Approbations',
							note: 'En attente d’approbation'
						},
						{
							text: 'Envoyées',
							note: 'Publiées'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Y a-t-il des frais par publication ?',
				answer: [
					'Non. PostMovo est facturé par canal connecté, jamais par publication. L’offre gratuite couvre jusqu’à trois canaux.'
				]
			},
			{
				question: 'Chaque canal peut-il publier selon son propre planning ?',
				answer: [
					'Oui. Chaque canal a sa propre file d’attente, avec ses horaires de publication et son fuseau horaire. Une publication ajoutée à une file d’attente prend le prochain créneau libre de ce canal.'
				]
			},
			{
				question: 'Puis-je déplacer une publication après l’avoir programmée ?',
				answer: [
					'Oui. Faites-la glisser vers un nouvel horaire dans la vue jour ou semaine du calendrier. Elle se cale par pas de 15 minutes et le nouvel horaire est enregistré dès que vous relâchez.'
				]
			},
			{
				question: 'Un agent IA peut-il programmer des publications à ma place ?',
				answer: [
					'Oui. Connectez Claude, ChatGPT, Cursor ou un autre client MCP au serveur MCP de PostMovo. Ce qu’il programme apparaît sur votre calendrier, où vous pouvez le relire.',
					'Pour YouTube, il prépare des brouillons, et vous validez chaque mise en ligne dans PostMovo.'
				]
			}
		]
	},
	create: {
		headline: 'Un tableau d’idées pour vos publications sur les réseaux sociaux',
		lead: 'Notez vos idées dès qu’elles vous viennent, classez-les avec des étiquettes et transformez les meilleures en publications le moment venu.',
		sections: [
			{
				title: 'Gardez toutes vos idées au même endroit',
				body: 'Rassemblez vos idées sur un seul tableau plutôt que dans des notes, des conversations et des captures d’écran. Une idée peut tenir en une ligne à peine ébauchée. Vous déciderez plus tard si elle devient une publication.',
				points: [
					'Un seul tableau pour toutes vos idées',
					'Les notes en vrac sont les bienvenues',
					'Une idée reste une idée tant que vous n’en faites pas une publication'
				],
				aside: {
					label: 'Sur le tableau',
					rows: [
						{
							text: 'Une question posée par un client',
							note: 'Idée'
						},
						{
							text: 'Les coulisses de la nouvelle version',
							note: 'Idée'
						},
						{
							text: 'Trois erreurs que nous avons faites cette année',
							note: 'Idée'
						}
					]
				}
			},
			{
				title: 'Des étiquettes pour un tableau toujours lisible',
				body: 'Étiquetez vos idées par thème, par campagne ou par format : les idées liées se retrouvent ensemble quand vous planifiez la semaine.',
				points: [
					'Des étiquettes par thème et par campagne',
					'Regroupez les idées par format',
					'Retrouvez plus vite les idées liées'
				],
				aside: {
					label: 'Exemples d’étiquettes',
					rows: [
						{
							text: 'Lancement',
							note: 'Campagne'
						},
						{
							text: 'Tutoriel',
							note: 'Thème'
						},
						{
							text: 'Vidéo courte',
							note: 'Format'
						}
					]
				}
			},
			{
				title: 'Des modèles pour vos publications récurrentes',
				body: 'Enregistrez comme modèle la trame d’une publication que vous écrivez souvent, par exemple un point hebdomadaire ou une annonce de lancement. La prochaine fois, partez du modèle et ne changez que ce qui est nouveau.',
				points: [
					'Modèles de publication réutilisables',
					'Partez d’un modèle, puis modifiez',
					'Moins de saisie pour les publications récurrentes'
				],
				aside: {
					label: 'De bons modèles',
					rows: [
						{
							text: 'Point hebdomadaire',
							note: 'Chaque vendredi'
						},
						{
							text: 'Annonce d’une nouvelle vidéo',
							note: 'À chaque mise en ligne'
						},
						{
							text: 'Note de version',
							note: 'À chaque lancement'
						}
					]
				}
			},
			{
				title: 'De l’idée à la publication programmée',
				body: 'Quand une idée est prête, transformez-la en publication. Donnez à chaque canal sa propre version, puis choisissez un horaire ou ajoutez-la à une file d’attente.',
				points: [
					'Transformez une idée en publication',
					'Une version par canal',
					'Programmez-la ou ajoutez-la à une file d’attente'
				],
				aside: {
					label: 'De l’idée à la publication',
					rows: [
						{
							text: 'Choisissez une idée sur le tableau'
						},
						{
							text: 'Transformez-la en publication et ajustez chaque version'
						},
						{
							text: 'Programmez-la ou ajoutez-la à une file d’attente'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'À quoi sert le tableau d’idées ?',
				answer: [
					'Il conserve vos idées de publications jusqu’au moment de les rédiger. Vous pouvez leur ajouter des étiquettes et transformer n’importe laquelle en publication.'
				]
			},
			{
				question: 'Une idée se publie-t-elle toute seule ?',
				answer: [
					'Non. Une idée reste sur le tableau tant que vous ne l’avez pas transformée en publication et programmée.'
				]
			},
			{
				question: 'Les étiquettes et les modèles sont-ils inclus ?',
				answer: ['Oui. Ils font partie de toutes les offres, y compris l’offre gratuite.']
			},
			{
				question: 'Puis-je utiliser le tableau d’idées gratuitement ?',
				answer: [
					'Oui. L’offre gratuite conserve jusqu’à 100 idées. Les offres payantes n’ont pas de limite.'
				]
			}
		]
	},
	community: {
		headline: 'Une seule boîte de réception pour vos commentaires sur les réseaux sociaux',
		lead: 'Lisez les commentaires de vos canaux et répondez-y au même endroit, avec des réponses enregistrées pour les questions qui reviennent chaque semaine.',
		sections: [
			{
				title: 'Les commentaires de vos canaux dans une seule liste',
				body: 'Communauté rassemble les commentaires dans une seule boîte de réception : vous répondez sans vous rendre sur chaque réseau.',
				points: [
					'Une seule boîte de réception pour les commentaires',
					'Plus besoin de passer d’une application à l’autre',
					'Répondez sans quitter PostMovo'
				],
				aside: {
					label: 'Répondre à un commentaire',
					rows: [
						{
							text: 'Ouvrez Communauté'
						},
						{
							text: 'Choisissez un commentaire'
						},
						{
							text: 'Rédigez votre réponse et envoyez-la'
						}
					]
				}
			},
			{
				title: 'Des réponses enregistrées pour les questions fréquentes',
				body: 'Enregistrez une réponse que vous écrivez souvent et insérez-la en un clic. Idéal pour les questions qui reviennent chaque semaine.',
				points: [
					'Enregistrez une réponse une seule fois',
					'Insérez-la en un clic',
					'Pratique pour les prix, les liens et les horaires d’ouverture'
				],
				aside: {
					label: 'Des réponses à enregistrer',
					rows: [
						{
							text: 'Où puis-je l’acheter ?',
							note: 'Lien vers la boutique'
						},
						{
							text: 'À quand la prochaine vidéo ?',
							note: 'Vos jours de publication'
						},
						{
							text: 'Livrez-vous à l’étranger ?',
							note: 'Conditions de livraison'
						}
					]
				}
			},
			{
				title: 'Gardez le rythme quand les commentaires s’accumulent',
				body: 'Triez les publications des plus récentes aux plus anciennes ou par nombre de commentaires sans réponse, et filtrez par canal ou par statut. Quand vous en avez fini avec une publication, marquez tous ses commentaires comme traités.',
				points: [
					'Tri par date ou par commentaires sans réponse',
					'Filtres par canal et par statut',
					'Tout marquer comme traité'
				],
				aside: {
					label: 'Vider une boîte de réception chargée',
					rows: [
						{
							text: 'Triez par commentaires sans réponse'
						},
						{
							text: 'Utilisez une réponse enregistrée quand elle convient'
						},
						{
							text: 'Marquez le reste comme traité'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Avec quels réseaux la boîte de réception Communauté fonctionne-t-elle ?',
				answer: [
					'Avec les canaux indiqués comme disponibles sur cette page. D’autres s’ajouteront à mesure que chaque réseau approuvera l’application PostMovo.'
				]
			},
			{
				question: 'Que sont les réponses enregistrées ?',
				answer: [
					'Des réponses que vous rédigez une fois et que vous gardez. Insérez-en une dans votre message en un clic.'
				]
			},
			{
				question: 'Puis-je masquer un commentaire ?',
				answer: [
					'Oui. Depuis la boîte de réception, vous pouvez répondre à un commentaire, le masquer ou le marquer comme traité.'
				]
			},
			{
				question: 'La boîte de réception Communauté est-elle incluse dans le prix ?',
				answer: ['Oui. Elle fait partie de toutes les offres, y compris l’offre gratuite.']
			}
		]
	},
	insights: {
		headline: 'Des statistiques de réseaux sociaux à lire en dix minutes',
		lead: 'Suivez les résultats de vos canaux et de vos publications, repérez ce qui a marché et exportez un rapport quand vous en avez besoin.',
		sections: [
			{
				title: 'Les chiffres qui comptent pour chaque canal',
				body: 'La section Statistiques affiche les vues, l’engagement, les abonnés, la durée de visionnage et les partages de vos canaux : vous voyez si la semaine a été en hausse, en baisse ou stable.',
				points: ['Vues et engagement', 'Évolution des abonnés', 'Durée de visionnage et partages'],
				aside: {
					label: 'Ce que montre Statistiques',
					rows: [
						{
							text: 'Vues',
							note: 'Combien de fois vos publications ont été vues'
						},
						{
							text: 'Engagement',
							note: 'Comment les gens ont réagi'
						},
						{
							text: 'Abonnés',
							note: 'Ceux qui ont voulu en voir plus'
						},
						{
							text: 'Durée de visionnage',
							note: 'Combien de temps les gens sont restés'
						}
					]
				}
			},
			{
				title: 'Repérez les publications qui ont marché',
				body: 'Un tableau liste chaque publication avec ses chiffres. Triez-le par vues, mentions J’aime, commentaires ou taux d’engagement pour voir vos meilleures publications, puis créez-en d’autres du même genre.',
				points: [
					'Un tableau de vos publications',
					'Triez pour trouver les meilleures',
					'Voyez les résultats de chaque publication'
				],
				aside: {
					label: 'Le point de la semaine',
					rows: [
						{
							text: 'Comparez cette semaine à la précédente'
						},
						{
							text: 'Triez le tableau des publications'
						},
						{
							text: 'Notez ce que vous essaierez ensuite'
						}
					]
				}
			},
			{
				title: 'Des rapports à transmettre',
				body: 'Exportez un rapport au format PDF ou Markdown. Vous pouvez aussi transformer un résumé en publication pour partager vos progrès.',
				points: ['Rapports PDF', 'Rapports Markdown', 'Transformez un résumé en publication'],
				aside: {
					label: 'Exporter en',
					rows: [
						{
							text: 'PDF',
							note: 'À envoyer ou à imprimer'
						},
						{
							text: 'Markdown',
							note: 'À coller dans vos notes'
						},
						{
							text: 'Publication',
							note: 'Pour partager vos progrès'
						}
					]
				}
			},
			{
				title: 'Un objectif de publication bien visible',
				body: 'Fixez un objectif de publication hebdomadaire pour chaque canal et suivez votre série sur la page Accueil. Vous voyez d’un coup d’œil si la semaine est en bonne voie.',
				points: [
					'Un objectif hebdomadaire par canal',
					'Votre série en cours',
					'Un bilan sur la page Accueil'
				],
				aside: {
					label: 'Le bilan de la page Accueil',
					rows: [
						{
							text: 'Objectif de publication',
							note: 'Ce que vous prévoyez de publier chaque semaine'
						},
						{
							text: 'Série',
							note: 'Semaines d’affilée avec une publication envoyée'
						},
						{
							text: 'Score de commentaires',
							note: 'Votre régularité à répondre aux commentaires'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Quels réseaux la section Statistiques couvre-t-elle ?',
				answer: [
					'Les canaux indiqués comme disponibles sur cette page. D’autres s’ajouteront à mesure que chaque réseau approuvera l’application PostMovo.'
				]
			},
			{
				question: 'Puis-je exporter mes statistiques ?',
				answer: ['Oui. Exportez un rapport au format PDF ou Markdown.']
			},
			{
				question: 'Un agent IA peut-il lire mes statistiques ?',
				answer: [
					'Oui. Un agent IA connecté au serveur MCP de PostMovo peut lire les chiffres de chaque publication : vous pouvez donc lui demander lesquelles ont le mieux marché.',
					'Les chiffres de YouTube font exception : vous les voyez dans PostMovo, mais pas les agents connectés.'
				]
			},
			{
				question: 'La section Statistiques est-elle incluse dans le prix ?',
				answer: ['Oui. Elle fait partie de toutes les offres, y compris l’offre gratuite.']
			}
		]
	},
	collaborate: {
		headline: 'Collaborez sur vos réseaux sociaux, avec validation intégrée',
		lead: 'Réunissez votre équipe dans un même espace de travail, décidez qui rédige, qui valide et qui consulte seulement, et ne laissez rien partir sans relecture.',
		sections: [
			{
				title: 'Toute l’équipe pour un seul prix',
				body: 'PostMovo est facturé par canal connecté, pas par personne. Avec l’offre Team, invitez autant de personnes que nécessaire : la facture ne change que lorsque vous ajoutez des canaux à votre offre.',
				points: [
					'Membres d’équipe illimités avec l’offre Team',
					'Aucuns frais par personne',
					'Un seul prix par canal connecté'
				],
				aside: {
					label: 'Avec l’offre Team',
					rows: [
						{
							text: 'Canaux connectés',
							note: 'Facturés par canal'
						},
						{
							text: 'Membres d’équipe',
							note: 'Sans frais'
						},
						{
							text: 'Espaces de travail',
							note: 'Plusieurs'
						}
					]
				}
			},
			{
				title: 'Un rôle pour chacun',
				body: 'Donnez à chaque personne l’accès dont elle a besoin. Les admins gèrent l’espace de travail, les éditeurs rédigent et programment, les approbateurs relisent les publications, et les lecteurs consultent sans rien modifier.',
				points: [
					'Admin, Éditeur, Approbateur et Lecteur',
					'Le rôle Approbateur convient aux clients',
					'Les lecteurs ne peuvent pas modifier les publications'
				],
				aside: {
					label: 'Rôles',
					rows: [
						{
							text: 'Admin',
							note: 'Gère l’espace de travail'
						},
						{
							text: 'Éditeur',
							note: 'Rédige et programme'
						},
						{
							text: 'Approbateur',
							note: 'Relit et valide'
						},
						{
							text: 'Lecteur',
							note: 'Consulte, ne modifie rien'
						}
					]
				}
			},
			{
				title: 'Une relecture avant toute mise en ligne',
				body: 'Un éditeur envoie une publication à un approbateur, et elle attend dans l’onglet Approbations de la page Publier jusqu’à ce qu’elle soit validée. Un espace de travail peut aussi exiger une validation pour chaque publication, ce qui convient bien au travail pour des clients.',
				points: [
					'Envoyez une publication en validation',
					'Un seul onglet Approbations pour ce qui attend',
					'Exigez une validation pour chaque publication'
				],
				aside: {
					label: 'Une validation',
					rows: [
						{
							text: 'Un éditeur rédige une publication et l’envoie en validation'
						},
						{
							text: 'L’approbateur ouvre Approbations et la valide'
						},
						{
							text: 'La publication part à l’heure programmée'
						}
					]
				}
			},
			{
				title: 'Les agents rédigent, les humains décident',
				body: 'Un agent IA connecté via MCP peut préparer des publications pour l’équipe. Autorisez-lui un espace de travail ou tous, et relisez ce qu’il écrit avant toute mise en ligne.',
				points: [
					'Agents IA via MCP',
					'Un espace de travail ou tous',
					'Relecture avant publication'
				],
				aside: {
					label: 'Avec un agent IA',
					rows: [
						{
							text: 'Connectez l’agent à PostMovo'
						},
						{
							text: 'Demandez-lui des brouillons'
						},
						{
							text: 'Relisez-les, puis programmez'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Combien coûte un membre d’équipe ?',
				answer: [
					'Rien. Les offres sont facturées par canal connecté, et l’offre Team inclut un nombre illimité de membres.'
				]
			},
			{
				question: 'Peut-on valider des publications sans pouvoir en rédiger ?',
				answer: [
					'Oui. Un approbateur relit et valide les publications, mais ne peut ni les rédiger ni les publier : idéal pour un client ou un responsable.'
				]
			},
			{
				question: 'Où apparaissent les publications en attente de validation ?',
				answer: [
					'Dans l’onglet Approbations de la page Publier, qui liste toutes les publications en attente d’une décision.'
				]
			},
			{
				question: 'Quelle offre inclut la validation des publications ?',
				answer: [
					'L’offre Team. Elle ajoute un nombre illimité de membres, des niveaux d’accès, la validation des contenus et plusieurs espaces de travail.'
				]
			}
		]
	}
};

export default features;
