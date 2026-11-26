
// ==========================================
// CRYPTOSCOPE - DASHBOARD JAVASCRIPT
// ==========================================

let bitcoinChart = null;

// ==========================================
// FORMATAGE DES DONNEES
// ==========================================

function formatPrice(price) {
    return new Intl.NumberFormat("fr-FR", {
        style: "currency",
        currency: "USD",
        maximumFractionDigits: price < 1 ? 4 : 2
    }).format(price);
}

function formatCompact(value) {
    return new Intl.NumberFormat("fr-FR", {
        notation: "compact",
        maximumFractionDigits: 2
    }).format(value) + " $";
}

function formatPercentage(value) {
    if (value === null || value === undefined) {
        return "Indisponible";
    }

    const sign = value >= 0 ? "+" : "";

    return sign + value.toFixed(2) + " %";
}

// ==========================================
// RECUPERATION DES PRIX
// ==========================================

async function loadCryptos() {
    try {
        const response = await fetch("/api/markets", {
            cache: "no-store"
        });

        if (!response.ok) {
            throw new Error("Erreur HTTP : " + response.status);
        }

        const cryptos = await response.json();

        if (!Array.isArray(cryptos)) {
            throw new Error("Format des donnees invalide");
        }

        let totalVolume = 0;

        cryptos.forEach((crypto) => {

            totalVolume += crypto.total_volume || 0;

            // Cartes principales
            const card = document.querySelector(
                `.crypto-card[data-crypto="${crypto.id}"]`
            );

            if (card) {
                card.querySelector(".crypto-price").textContent =
                    formatPrice(crypto.current_price);

                const change = card.querySelector(".crypto-change");

                if (change) {
                    change.textContent = formatPercentage(
                        crypto.price_change_percentage_24h
                    );

                    change.classList.remove(
                        "positive",
                        "negative",
                        "neutral"
                    );

                    if (crypto.price_change_percentage_24h === null ||
                        crypto.price_change_percentage_24h === undefined) {
                        change.classList.add("neutral");
                    } else {
                        change.classList.add(
                            crypto.price_change_percentage_24h >= 0
                                ? "positive"
                                : "negative"
                        );
                    }
                }
            }

            // Marche recent
            const marketItem = document.querySelector(
                `.market-item[data-crypto="${crypto.id}"]`
            );

            if (marketItem) {
                marketItem.querySelector(".market-price").textContent =
                    formatPrice(crypto.current_price);
            }

            // Tableau du marche
            const tableRow = document.querySelector(
                `tbody tr[data-crypto="${crypto.id}"]`
            );

            if (tableRow) {
                tableRow.querySelector(".table-price").textContent =
                    formatPrice(crypto.current_price);

                const tableChange =
                    tableRow.querySelector(".table-change");

                tableChange.textContent = formatPercentage(
                    crypto.price_change_percentage_24h
                );

                tableChange.classList.remove(
                    "positive",
                    "negative",
                    "neutral"
                );

                if (crypto.price_change_percentage_24h === null ||
                    crypto.price_change_percentage_24h === undefined) {
                    tableChange.classList.add("neutral");
                } else {
                    tableChange.classList.add(
                        crypto.price_change_percentage_24h >= 0
                            ? "positive"
                            : "negative"
                    );
                }

                tableRow.querySelector(".table-volume").textContent =
                    formatCompact(crypto.total_volume);
            }
        });

        // Volume cumule
        const volumeCard = document.querySelector(
            '[data-summary="volume"]'
        );

        if (volumeCard) {
            volumeCard.querySelector(".crypto-price").textContent =
                formatCompact(totalVolume);
        }

        console.log("CryptoScope : prix mis a jour !");

    } catch (error) {
        console.error("Erreur recuperation des prix :", error);
    }
}

// ==========================================
// RECUPERATION DE L'HISTORIQUE BITCOIN
// ==========================================

async function loadBitcoinChart() {
    try {
        const response = await fetch("/api/history", {
            cache: "no-store"
        });

        if (!response.ok) {
            throw new Error("Erreur historique : " + response.status);
        }

        const history = await response.json();

        if (!history.prices || history.prices.length === 0) {
            throw new Error("Aucune donnee historique disponible");
        }

        if (typeof Chart === "undefined") {
            throw new Error("La bibliotheque Chart.js n'est pas chargee");
        }

        const labels = history.prices.map((point) => {
            return new Date(point[0]).toLocaleString("fr-FR", {
                day: "2-digit",
                month: "short",
                hour: "2-digit",
                minute: "2-digit"
            });
        });

        const prices = history.prices.map((point) => point[1]);

        const canvas = document.getElementById("bitcoinChart");

        if (!canvas) {
            throw new Error("Graphique Bitcoin introuvable dans le HTML");
        }

        // Suppression de l'ancien graphique
        if (bitcoinChart) {
            bitcoinChart.destroy();
        }

        // Creation du graphique
        bitcoinChart = new Chart(canvas, {

            type: "line",

            data: {
                labels: labels,

                datasets: [{
                    label: "Bitcoin (USD)",
                    data: prices,

                    borderColor: "#3978ff",
                    backgroundColor: "rgba(57, 120, 255, 0.12)",

                    borderWidth: 2,
                    fill: true,
                    tension: 0.35,

                    pointRadius: 0,
                    pointHoverRadius: 5,
                    pointHoverBackgroundColor: "#ffffff"
                }]
            },

            options: {
                responsive: true,
                maintainAspectRatio: false,

                interaction: {
                    intersect: false,
                    mode: "index"
                },

                plugins: {
                    legend: {
                        labels: {
                            color: "#aab8d0"
                        }
                    },

                    tooltip: {
                        callbacks: {
                            label: function(context) {
                                return new Intl.NumberFormat("fr-FR", {
                                    style: "currency",
                                    currency: "USD"
                                }).format(context.parsed.y);
                            }
                        }
                    }
                },

                scales: {
                    x: {
                        ticks: {
                            color: "#8190aa",
                            maxTicksLimit: 7
                        },

                        grid: {
                            color: "rgba(129, 144, 170, 0.08)"
                        }
                    },

                    y: {
                        ticks: {
                            color: "#8190aa",

                            callback: function(value) {
                                return value.toLocaleString("fr-FR") + " $";
                            }
                        },

                        grid: {
                            color: "rgba(129, 144, 170, 0.12)"
                        }
                    }
                }
            }
        });

        console.log("Graphique Bitcoin charge avec succes !");

    } catch (error) {
        console.error("Erreur graphique Bitcoin :", error);
    }
}

// ==========================================
// RECUPERATION DES ANALYSES
// ==========================================

async function loadAnalysis() {
    try {
        const response = await fetch("/api/analysis", {
            cache: "no-store"
        });

        if (!response.ok) {
            throw new Error("Erreur HTTP : " + response.status);
        }

        const analyses = await response.json();

        if (!Array.isArray(analyses)) {
            throw new Error("Format des analyses invalide");
        }

        analyses.forEach((analysis) => {

            // Recherche de la carte correspondante
            const card = document.querySelector(
                `.rule-card[data-analysis="${analysis.category}"]`
            );

            if (!card) {
                return;
            }

            // Mise a jour du titre
            const title = card.querySelector("h4");

            if (title) {
                title.textContent = analysis.title;
            }

            // Mise a jour du message
            const message = card.querySelector(".analysis-message");

            if (message) {
                message.textContent = analysis.message;
            }

            // Mise a jour du niveau d'analyse
            card.classList.remove(
                "analysis-normal",
                "analysis-attention"
            );

            card.classList.add(
                analysis.level === "attention"
                    ? "analysis-attention"
                    : "analysis-normal"
            );
        });

        console.log("CryptoScope : analyses mises a jour !");

    } catch (error) {
        console.error("Erreur recuperation des analyses :", error);
    }
}

// ==========================================
// DEMARRAGE DU DASHBOARD
// ==========================================

loadCryptos();
loadBitcoinChart();
loadAnalysis();

// Actualisation des prix toutes les 10 minutes
setInterval(loadCryptos, 600000);

// Actualisation de l'historique toutes les 10 minutes
setInterval(loadBitcoinChart, 600000);

// Actualisation des analyses toutes les 10 minutes
setInterval(loadAnalysis, 600000);
