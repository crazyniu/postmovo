import type en from '../en/features';

// Feature page texts (`/features/<slug>`). `{free}` (how many channels are free), `{price}` (a
// price with its currency sign: never type a number or a sign next to it) and `{name}` (the
// feature's name, e.g. "Analysen") are filled in by the page. `{name}` sits in quotes or before a
// colon so the sentence needs no verb agreement with it. App pages and tabs: Veröffentlichen,
// Community, Analysen, Startseite, Prüfung, Warteschlange, Entwürfe, Gesendet. Roles: Admin,
// Editor, Freigeber, Betrachter.
const features: typeof en = {
	page: {
		cta: 'Kostenlos starten',
		pricing: 'Preise ansehen',
		note: 'Kostenlos für bis zu {free} Kanäle, danach {price} pro Kanal und Monat',
		sectionsLabel: '{name}: die Funktionen im Überblick',
		worksTitle: '„{name}“ funktioniert mit diesen Kanälen',
		worksText:
			'Einige Netzwerke sind schon heute offen. Die anderen folgen, sobald das jeweilige Netzwerk die PostMovo-App freigibt.',
		availableNow: 'Jetzt verfügbar',
		openingNext: 'Folgt als Nächstes',
		moreTitle: 'Mehr in PostMovo',
		moreText: 'Ein Workspace für Ideen, Veröffentlichung, Kommentare, Zahlen und dein Team.',
		hub: {
			title: 'Ein Social-Media-Management-Tool, von Anfang bis Ende',
			lead: 'Sammle Ideen, plane Beiträge, beantworte Kommentare und lies die Zahlen in einem Workspace: allein, im Team oder über einen KI-Agenten.',
			more: 'Mehr zu „{name}“'
		}
	},
	publish: {
		headline: 'Ein Social-Media-Kalender mit Drag-and-drop',
		lead: 'Plane die Woche in einem Kalender, gib jedem Kanal eine eigene Warteschlange mit eigenen Posting-Zeiten, und PostMovo veröffentlicht jeden Beitrag pünktlich.',
		sections: [
			{
				title: 'Sieh die ganze Woche, bevor sie rausgeht',
				body: 'Der Kalender hat eine Tages-, eine Wochen- und eine Monatsansicht. In der Tages- und Wochenansicht ziehst du einen geplanten Beitrag auf eine neue Uhrzeit, und er rastet in 15-Minuten-Schritten ein. Die neue Zeit wird gespeichert, sobald du loslässt, und du kannst das rückgängig machen.',
				points: [
					'Tages-, Wochen- und Monatsansicht',
					'Beitrag zum Verschieben einfach ziehen',
					'Zeiten rasten in 15-Minuten-Schritten ein'
				],
				aside: {
					label: 'Beitrag verschieben',
					rows: [
						{
							text: 'Öffne die Wochenansicht'
						},
						{
							text: 'Zieh den Beitrag auf eine neue Uhrzeit'
						},
						{
							text: 'Lass los, und die Zeit ist gespeichert'
						}
					]
				}
			},
			{
				title: 'Eine Warteschlange für jeden Kanal',
				body: 'Lege für jeden Kanal Posting-Zeiten und eine Zeitzone fest. Füge einen Beitrag zur Warteschlange hinzu, und er bekommt die nächste freie Zeit dieses Kanals. Pausierst du eine Warteschlange, warten ihre geplanten Beiträge, bis du sie fortsetzt.',
				points: [
					'Posting-Zeiten für jeden Kanal',
					'Eine Zeitzone für jeden Kanal',
					'Warteschlange pausieren und fortsetzen'
				],
				aside: {
					label: 'So funktioniert eine Warteschlange',
					rows: [
						{
							text: 'Lege die Posting-Zeiten für einen Kanal fest'
						},
						{
							text: 'Füge einen Beitrag zu seiner Warteschlange hinzu'
						},
						{
							text: 'Der Beitrag bekommt die nächste freie Zeit'
						}
					]
				}
			},
			{
				title: 'Ein Beitrag, eine Version für jeden Kanal',
				body: 'Schreib einen Beitrag einmal und pass dann Text, Medien und Einstellungen für jeden Kanal an. Der Beitragseditor prüft Länge und Medienlimits für jedes Netzwerk, bevor du planst.',
				points: [
					'Text und Medien für jeden Kanal',
					'Prüfung von Länge und Medien vor dem Planen',
					'Ersten Kommentar planen'
				],
				aside: {
					label: 'Eine Idee, drei Versionen',
					rows: [
						{
							text: 'YouTube',
							note: 'Ein Short mit Titel und Beschreibung'
						},
						{
							text: 'Discord',
							note: 'Eine Kanalankündigung'
						},
						{
							text: 'Telegram',
							note: 'Ein Kanalbeitrag'
						}
					]
				}
			},
			{
				title: 'Behalte im Blick, wo jeder Beitrag steht',
				body: 'Die Seite „Veröffentlichen“ hat für jede Phase einen Tab. So weißt du immer, was geplant ist, woran noch geschrieben wird, was auf Freigabe wartet und was schon draußen ist. Einen gesendeten Beitrag kannst du außerdem von YouTube, Bluesky, Mastodon, WordPress und anderen Netzwerken, die es erlauben, löschen, ohne PostMovo zu verlassen.',
				points: [
					'Tabs „Warteschlange“, „Entwürfe“, „Freigaben“ und „Gesendet“',
					'Listenansicht und Kalenderansicht',
					'Gesendeten Beitrag im Netzwerk löschen'
				],
				aside: {
					label: 'Tabs in „Veröffentlichen“',
					rows: [
						{
							text: 'Warteschlange',
							note: 'Zum Veröffentlichen geplant'
						},
						{
							text: 'Entwürfe',
							note: 'Noch in Arbeit'
						},
						{
							text: 'Freigaben',
							note: 'Wartet auf Freigabe'
						},
						{
							text: 'Gesendet',
							note: 'Veröffentlicht'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Zahle ich pro Beitrag?',
				answer: [
					'Nein. Bei PostMovo zahlst du pro verbundenem Kanal, nie pro Beitrag. Der kostenlose Tarif deckt bis zu drei Kanäle ab.'
				]
			},
			{
				question: 'Kann jeder Kanal nach seinem eigenen Zeitplan posten?',
				answer: [
					'Ja. Jeder Kanal hat eine eigene Warteschlange mit eigenen Posting-Zeiten und eigener Zeitzone. Ein Beitrag, den du zu einer Warteschlange hinzufügst, bekommt die nächste freie Zeit dieses Kanals.'
				]
			},
			{
				question: 'Kann ich einen Beitrag nach dem Planen noch verschieben?',
				answer: [
					'Ja. Zieh ihn in der Tages- oder Wochenansicht des Kalenders auf eine neue Uhrzeit. Er rastet in 15-Minuten-Schritten ein, und die neue Zeit wird gespeichert, sobald du loslässt.'
				]
			},
			{
				question: 'Kann ein KI-Agent Beiträge für mich planen?',
				answer: [
					'Ja. Verbinde Claude, ChatGPT, Cursor oder einen anderen MCP-Client mit dem MCP-Server von PostMovo. Was er plant, erscheint in deinem Kalender, wo du es prüfen kannst.',
					'Für YouTube bereitet er Entwürfe vor, und du gibst jeden Upload in PostMovo frei.'
				]
			}
		]
	},
	create: {
		headline: 'Ein Ideen-Board für deine Social-Media-Beiträge',
		lead: 'Speichere Ideen, sobald sie dir kommen, versieh sie mit Tags und mach aus den besten Beiträge, wenn du so weit bist.',
		sections: [
			{
				title: 'Alle Ideen an einem Ort',
				body: 'Sammle Ideen auf einem Board statt in Notizen, Chats und Screenshots. Eine Idee darf eine grobe Zeile sein. Ob ein Beitrag daraus wird, entscheidest du später.',
				points: [
					'Ein Board für alle Ideen',
					'Grobe Notizen reichen',
					'Eine Idee bleibt eine Idee, bis du einen Beitrag daraus machst'
				],
				aside: {
					label: 'Auf dem Board',
					rows: [
						{
							text: 'Eine Frage von einem Kunden',
							note: 'Idee'
						},
						{
							text: 'Hinter den Kulissen des neuen Release',
							note: 'Idee'
						},
						{
							text: 'Drei Fehler, die wir dieses Jahr gemacht haben',
							note: 'Idee'
						}
					]
				}
			},
			{
				title: 'Tags, die das Board übersichtlich halten',
				body: 'Versieh Ideen mit Tags nach Thema, Kampagne oder Format. So stehen verwandte Ideen beisammen, wenn du die Woche planst.',
				points: [
					'Tags für Themen und Kampagnen',
					'Ideen nach Format gruppieren',
					'Verwandte Ideen schneller finden'
				],
				aside: {
					label: 'Beispiel-Tags',
					rows: [
						{
							text: 'Launch',
							note: 'Kampagne'
						},
						{
							text: 'Anleitung',
							note: 'Thema'
						},
						{
							text: 'Kurzvideo',
							note: 'Format'
						}
					]
				}
			},
			{
				title: 'Vorlagen für Beiträge, die sich wiederholen',
				body: 'Speichere den Aufbau eines Beitrags, den du oft schreibst, als Vorlage, etwa ein Wochen-Update oder eine Launch-Ankündigung. Beim nächsten Mal startest du mit der Vorlage und änderst nur, was neu ist.',
				points: [
					'Wiederverwendbare Vorlagen für Beiträge',
					'Mit einer Vorlage starten, dann anpassen',
					'Weniger Tipparbeit bei wiederkehrenden Beiträgen'
				],
				aside: {
					label: 'Gute Vorlagen',
					rows: [
						{
							text: 'Wochen-Update',
							note: 'Jeden Freitag'
						},
						{
							text: 'Ankündigung eines neuen Videos',
							note: 'Bei jedem Upload'
						},
						{
							text: 'Release-Notiz',
							note: 'Bei jedem Launch'
						}
					]
				}
			},
			{
				title: 'Von der Idee zum geplanten Beitrag',
				body: 'Wenn eine Idee so weit ist, mach einen Beitrag daraus. Gib jedem Kanal eine eigene Version, dann wähl eine Zeit oder füge ihn zu einer Warteschlange hinzu.',
				points: [
					'Aus einer Idee einen Beitrag machen',
					'Eine Version für jeden Kanal',
					'Einplanen oder zu einer Warteschlange hinzufügen'
				],
				aside: {
					label: 'Von der Idee zum Beitrag',
					rows: [
						{
							text: 'Wähl eine Idee vom Board'
						},
						{
							text: 'Mach einen Beitrag daraus und pass jede Version an'
						},
						{
							text: 'Plane ihn ein oder füge ihn zu einer Warteschlange hinzu'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Wofür ist das Ideen-Board da?',
				answer: [
					'Es bewahrt Beitragsideen auf, bis du so weit bist, sie auszuschreiben. Du kannst Ideen mit Tags versehen und aus jeder einen Beitrag machen.'
				]
			},
			{
				question: 'Wird eine Idee von selbst veröffentlicht?',
				answer: [
					'Nein. Eine Idee bleibt auf dem Board, bis du einen Beitrag daraus machst und ihn einplanst.'
				]
			},
			{
				question: 'Sind Tags und Vorlagen enthalten?',
				answer: ['Ja. Sie gehören zu jedem Tarif, auch zum kostenlosen.']
			},
			{
				question: 'Kann ich das Ideen-Board kostenlos nutzen?',
				answer: [
					'Ja. Der kostenlose Tarif speichert bis zu 100 Ideen, bezahlte Tarife beliebig viele.'
				]
			}
		]
	},
	community: {
		headline: 'Ein Social-Media-Posteingang für deine Kommentare',
		lead: 'Lies und beantworte Kommentare aus deinen Kanälen an einem Ort, mit gespeicherten Antworten für die Fragen, die jede Woche kommen.',
		sections: [
			{
				title: 'Kommentare aus deinen Kanälen in einer Liste',
				body: 'Der Bereich „Community“ holt Kommentare in einen Posteingang. So antwortest du, ohne jedes Netzwerk einzeln zu besuchen.',
				points: [
					'Ein Posteingang für Kommentare',
					'Kein Wechseln zwischen Apps',
					'Antworten, ohne PostMovo zu verlassen'
				],
				aside: {
					label: 'Kommentar beantworten',
					rows: [
						{
							text: 'Öffne „Community“'
						},
						{
							text: 'Wähl einen Kommentar'
						},
						{
							text: 'Schreib deine Antwort und sende sie'
						}
					]
				}
			},
			{
				title: 'Gespeicherte Antworten für häufige Fragen',
				body: 'Speichere eine Antwort, die du oft schreibst, und füge sie mit einem Klick ein. Ideal für die Fragen, die jede Woche wiederkommen.',
				points: [
					'Antwort einmal speichern',
					'Mit einem Klick einfügen',
					'Praktisch für Preise, Links und Öffnungszeiten'
				],
				aside: {
					label: 'Antworten, die sich lohnen',
					rows: [
						{
							text: 'Wo kann ich das kaufen?',
							note: 'Link zum Shop'
						},
						{
							text: 'Wann kommt das nächste Video?',
							note: 'Deine Posting-Tage'
						},
						{
							text: 'Versendet ihr ins Ausland?',
							note: 'Versandbedingungen'
						}
					]
				}
			},
			{
				title: 'Behalte den Überblick, wenn sich Kommentare stapeln',
				body: 'Sortiere Beiträge nach den neuesten oder nach den meisten unbeantworteten Kommentaren und filtere nach Kanal oder Status. Wenn du mit einem Beitrag durch bist, markiere alle seine Kommentare als beantwortet.',
				points: [
					'Sortieren: neueste oder meiste unbeantwortete',
					'Nach Kanal und Status filtern',
					'Alle als beantwortet markieren'
				],
				aside: {
					label: 'Vollen Posteingang abarbeiten',
					rows: [
						{
							text: 'Sortiere nach den meisten unbeantworteten'
						},
						{
							text: 'Nimm eine gespeicherte Antwort, wo eine passt'
						},
						{
							text: 'Markiere den Rest als beantwortet'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Mit welchen Netzwerken funktioniert Community?',
				answer: [
					'Mit den Kanälen, die auf dieser Seite als verfügbar markiert sind. Weitere kommen dazu, sobald das jeweilige Netzwerk die PostMovo-App freigibt.'
				]
			},
			{
				question: 'Was sind gespeicherte Antworten?',
				answer: [
					'Antworten, die du einmal schreibst und aufbewahrst. Mit einem Klick fügst du eine davon in deine Antwort ein.'
				]
			},
			{
				question: 'Kann ich einen Kommentar ausblenden?',
				answer: [
					'Ja. Im Posteingang kannst du auf einen Kommentar antworten, ihn ausblenden oder als beantwortet markieren.'
				]
			},
			{
				question: 'Ist Community im Preis enthalten?',
				answer: ['Ja. Community gehört zu jedem Tarif, auch zum kostenlosen.']
			}
		]
	},
	insights: {
		headline: 'Social-Media-Analysen, die du in zehn Minuten gelesen hast',
		lead: 'Sieh, wie deine Kanäle und Beiträge laufen, finde heraus, was gut ankam, und exportiere einen Bericht, wenn du einen brauchst.',
		sections: [
			{
				title: 'Die Zahlen, die für jeden Kanal zählen',
				body: 'Der Bereich „Analysen“ zeigt Aufrufe, Interaktionen, Follower, Wiedergabezeit und Shares für deine Kanäle. So erkennst du, ob eine Woche besser, schlechter oder gleich lief.',
				points: ['Aufrufe und Interaktionen', 'Follower-Entwicklung', 'Wiedergabezeit und Shares'],
				aside: {
					label: 'Das zeigt „Analysen“',
					rows: [
						{
							text: 'Aufrufe',
							note: 'Wie oft Beiträge gesehen wurden'
						},
						{
							text: 'Interaktionen',
							note: 'Wie Menschen reagiert haben'
						},
						{
							text: 'Follower',
							note: 'Wer mehr sehen will'
						},
						{
							text: 'Wiedergabezeit',
							note: 'Wie lange Menschen dranblieben'
						}
					]
				}
			},
			{
				title: 'Finde die Beiträge, die funktioniert haben',
				body: 'Eine Tabelle listet jeden Beitrag mit seinen Zahlen auf. Sortiere sie nach Aufrufen, Likes, Kommentaren oder Interaktionsrate, um deine besten Beiträge zu sehen, und mach dann mehr davon.',
				points: [
					'Eine Tabelle deiner Beiträge',
					'Sortieren und die besten finden',
					'Sehen, was jeder Beitrag gebracht hat'
				],
				aside: {
					label: 'Ein Wochen-Check',
					rows: [
						{
							text: 'Vergleiche diese Woche mit der Vorwoche'
						},
						{
							text: 'Sortiere die Beitragstabelle'
						},
						{
							text: 'Notiere, was du als Nächstes ausprobierst'
						}
					]
				}
			},
			{
				title: 'Berichte zum Weitergeben',
				body: 'Exportiere einen Bericht als PDF- oder Markdown-Datei. Du kannst auch aus einer Zusammenfassung einen Beitrag machen und so deinen Fortschritt teilen.',
				points: ['PDF-Berichte', 'Markdown-Berichte', 'Zusammenfassung als Beitrag teilen'],
				aside: {
					label: 'Exportieren als',
					rows: [
						{
							text: 'PDF',
							note: 'Zum Senden oder Drucken'
						},
						{
							text: 'Markdown',
							note: 'Zum Einfügen in deine Notizen'
						},
						{
							text: 'Beitrag',
							note: 'Zum Teilen deines Fortschritts'
						}
					]
				}
			},
			{
				title: 'Ein Posting-Ziel, das du vor Augen hast',
				body: 'Setz dir für jeden Kanal ein wöchentliches Posting-Ziel und verfolge deine Serie auf der Startseite der App. So siehst du auf einen Blick, ob die Woche im Plan liegt.',
				points: [
					'Ein Wochenziel für jeden Kanal',
					'Deine aktuelle Serie',
					'Eine Scorecard auf der Startseite'
				],
				aside: {
					label: 'Auf der Scorecard der Startseite',
					rows: [
						{
							text: 'Posting-Ziel',
							note: 'Was du dir pro Woche vorgenommen hast'
						},
						{
							text: 'Serie',
							note: 'Wochen in Folge mit einem gesendeten Beitrag'
						},
						{
							text: 'Kommentar-Score',
							note: 'Wie gut du mit Kommentaren Schritt hältst'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Für welche Netzwerke gibt es Analysen?',
				answer: [
					'Für die Kanäle, die auf dieser Seite als verfügbar markiert sind. Weitere kommen dazu, sobald das jeweilige Netzwerk die PostMovo-App freigibt.'
				]
			},
			{
				question: 'Kann ich meine Analysen exportieren?',
				answer: ['Ja. Exportiere einen Bericht als PDF- oder Markdown-Datei.']
			},
			{
				question: 'Kann ein KI-Agent meine Analysen lesen?',
				answer: [
					'Ja. Ein KI-Agent, der mit dem MCP-Server von PostMovo verbunden ist, kann die Zahlen jedes Beitrags lesen. So kannst du ihn fragen, welche Beiträge am besten liefen.',
					'Die Zahlen von YouTube sind die Ausnahme: Du siehst sie in PostMovo, verbundene Agenten sehen sie nicht.'
				]
			},
			{
				question: 'Sind die Analysen im Preis enthalten?',
				answer: ['Ja. Sie gehören zu jedem Tarif, auch zum kostenlosen.']
			}
		]
	},
	collaborate: {
		headline: 'Social-Media-Teamarbeit mit eingebauten Freigaben',
		lead: 'Hol dein Team in einen Workspace, lege fest, wer schreibt, wer freigibt und wer nur zuschaut, und lass nichts rausgehen, bevor es geprüft wurde.',
		sections: [
			{
				title: 'Das ganze Team zu einem Preis',
				body: 'Bei PostMovo zahlst du pro verbundenem Kanal, nicht pro Person. Im Team-Tarif lädst du so viele Personen ein, wie du brauchst, und die Rechnung ändert sich nur, wenn du deinem Tarif Kanäle hinzufügst.',
				points: [
					'Unbegrenzt viele Teammitglieder im Team-Tarif',
					'Keine Gebühr pro Person',
					'Ein Preis pro verbundenem Kanal'
				],
				aside: {
					label: 'Im Team-Tarif',
					rows: [
						{
							text: 'Verbundene Kanäle',
							note: 'Abrechnung pro Kanal'
						},
						{
							text: 'Teammitglieder',
							note: 'Kostenlos'
						},
						{
							text: 'Workspaces',
							note: 'Mehrere'
						}
					]
				}
			},
			{
				title: 'Für jede Person die passende Rolle',
				body: 'Gib jeder Person den Zugriff, den sie braucht. Admins verwalten den Workspace, Editoren schreiben und planen, Freigeber prüfen Beiträge, und Betrachter können alles ansehen, ohne etwas zu ändern.',
				points: [
					'Admin, Editor, Freigeber und Betrachter',
					'Freigeber ist die passende Rolle für Kunden',
					'Betrachter können Beiträge nicht ändern'
				],
				aside: {
					label: 'Rollen',
					rows: [
						{
							text: 'Admin',
							note: 'Verwaltet den Workspace'
						},
						{
							text: 'Editor',
							note: 'Schreibt und plant'
						},
						{
							text: 'Freigeber',
							note: 'Prüft und gibt frei'
						},
						{
							text: 'Betrachter',
							note: 'Schaut zu, ändert nichts'
						}
					]
				}
			},
			{
				title: 'Prüfen, bevor etwas rausgeht',
				body: 'Ein Editor schickt einen Beitrag an einen Freigeber, und der Beitrag wartet unter „Freigaben“ auf der Seite „Veröffentlichen“, bis er freigegeben ist. Ein Workspace kann die Prüfung auch für jeden Beitrag vorschreiben, was gut zur Arbeit für Kunden passt.',
				points: [
					'Beitrag zur Prüfung senden',
					'Ein Tab „Freigaben“ für alles, was wartet',
					'Prüfung für jeden Beitrag vorschreiben'
				],
				aside: {
					label: 'Eine Freigabe',
					rows: [
						{
							text: 'Ein Editor schreibt einen Beitrag und sendet ihn zur Prüfung'
						},
						{
							text: 'Der Freigeber öffnet „Freigaben“ und gibt ihn frei'
						},
						{
							text: 'Der Beitrag geht zur geplanten Zeit raus'
						}
					]
				}
			},
			{
				title: 'Agenten entwerfen, Menschen entscheiden',
				body: 'Ein über MCP verbundener KI-Agent kann Beiträge für das Team vorbereiten. Erlaube ihm einen Workspace oder alle und prüfe, was er schreibt, bevor etwas veröffentlicht wird.',
				points: [
					'KI-Agenten über MCP',
					'Ein Workspace oder alle',
					'Prüfung vor dem Veröffentlichen'
				],
				aside: {
					label: 'Mit einem KI-Agenten',
					rows: [
						{
							text: 'Verbinde den Agenten mit PostMovo'
						},
						{
							text: 'Lass ihn Entwürfe schreiben'
						},
						{
							text: 'Prüfe sie und plane sie dann ein'
						}
					]
				}
			}
		],
		faqs: [
			{
				question: 'Was kostet ein Teammitglied?',
				answer: [
					'Nichts. Die Tarife richten sich nach den verbundenen Kanälen, und im Team-Tarif gibt es unbegrenzt viele Teammitglieder.'
				]
			},
			{
				question: 'Kann jemand Beiträge freigeben, ohne sie schreiben zu können?',
				answer: [
					'Ja. Ein Freigeber prüft Beiträge und gibt sie frei, kann sie aber weder schreiben noch veröffentlichen. Das passt gut für Kunden oder Vorgesetzte.'
				]
			},
			{
				question: 'Wo erscheinen Beiträge, die auf die Freigabe warten?',
				answer: [
					'Unter „Freigaben“ auf der Seite „Veröffentlichen“. Dort steht jeder Beitrag, der auf eine Entscheidung wartet.'
				]
			},
			{
				question: 'In welchem Tarif sind Freigaben enthalten?',
				answer: [
					'Im Team-Tarif. Er bringt zusätzlich unbegrenzt viele Teammitglieder, Zugriffsstufen, die Freigabe von Inhalten und mehrere Workspaces.'
				]
			}
		]
	}
};

export default features;
