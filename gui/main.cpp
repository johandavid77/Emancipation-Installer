// emancipation-install-gui: interfaz gráfica propia del instalador.
// Lee el estado del sistema, escribe la configuración v1 (docs/config.md) y
// ejecuta el motor emancipation-install, pintando sus eventos JSON Lines
// (docs/events.md). Nunca instala por su cuenta: solo el motor lo hace.
#include <QtWidgets>
#include <QtCore>
#include <QResizeEvent>

namespace {

const char *kBrandDir = "/usr/share/emancipation-installer/branding/emancipation";
const char *kEngine = "/usr/bin/emancipation-install";
const char *kConfigPath = "/tmp/emancipation-gui-config.json";
const char *kLogPath = "/tmp/emancipation-install.log";

const char *kAccent = "#2ecc71";
const char *kBg = "#0b0f17";
const char *kSurface = "#121824";
const char *kBorder = "#334155";
const char *kText = "#ffffff";
const char *kMuted = "#cbd5e1";
const char *kError = "#e74c3c";
const char *kWarning = "#f1c40f";

QString humanSize(qint64 bytes)
{
    const double gib = double(bytes) / (1024.0 * 1024.0 * 1024.0);
    if (gib >= 1.0)
        return QString::number(gib, 'f', 1) + " GiB";
    return QString::number(double(bytes) / (1024.0 * 1024.0), 'f', 0) + " MiB";
}

QString detectTimezone()
{
    const QString target = QFileInfo("/etc/localtime").symLinkTarget();
    const QString prefix = "/usr/share/zoneinfo/";
    if (target.startsWith(prefix))
        return target.mid(prefix.size());
    const QByteArray tz = qgetenv("TZ");
    if (!tz.isEmpty())
        return QString::fromLocal8Bit(tz);
    return "UTC";
}

QString detectLanguage()
{
    // El live ya trae las locales; si LANG no sirve, usamos es_ES.UTF-8.
    const QByteArray lang = qgetenv("LANG");
    if (lang.contains(".") && lang.contains("_"))
        return QString::fromLocal8Bit(lang);
    return "es_ES.UTF-8";
}

} // namespace

class MainWindow : public QMainWindow
{
public:
    MainWindow();

private:
    void buildUi();
    QWidget *buildSidebar();
    QWidget *buildWelcome();
    QWidget *buildDisk();
    QWidget *buildUser();
    QWidget *buildSummary();
    QWidget *buildProgress();
    QWidget *buildDone();

    void refreshDisks();
    void updateDiskInfo();
    void addPartitionRow(int sizeMiB, const QString &fs, const QString &mount, const QString &label);
    void removePartitionRow();
    QJsonArray manualPartitions() const;
    bool validateManual();
    int selectedDiskMiB() const;
    void updateNav();
    void setStep(int page);
    bool validateDisk();
    bool validateUser();
    void fillSummary();
    void startInstall();
    void handleLine(const QByteArray &line);
    void finishInstall(bool ok, const QString &message);
    void appendLog(const QString &text, const QString &color = QString());
    void reboot();
    void resizeEvent(QResizeEvent *event) override;

    QWidget *m_sidebar = nullptr;
    QStackedWidget *m_stack = nullptr;
    QVector<QLabel *> m_stepLabels;
    QPushButton *m_back = nullptr;
    QPushButton *m_next = nullptr;

    // Bienvenida
    QComboBox *m_language = nullptr;

    // Disco
    QListWidget *m_disks = nullptr;
    QCheckBox *m_confirmErase = nullptr;
    QComboBox *m_diskMode = nullptr;
    QComboBox *m_diskTable = nullptr;
    QTableWidget *m_partitions = nullptr;
    QLabel *m_diskInfo = nullptr;
    QPushButton *m_addPart = nullptr;
    QPushButton *m_removePart = nullptr;
    QPushButton *m_autoPart = nullptr;
    QWidget *m_manualBox = nullptr;

    // Usuario
    QLineEdit *m_fullName = nullptr;
    QLineEdit *m_userName = nullptr;
    QLineEdit *m_hostname = nullptr;
    QLineEdit *m_password = nullptr;
    QLineEdit *m_password2 = nullptr;
    QComboBox *m_desktop = nullptr;
    QCheckBox *m_autologin = nullptr;

    // Resumen
    QTextBrowser *m_summary = nullptr;

    // Progreso
    QProgressBar *m_progress = nullptr;
    QLabel *m_status = nullptr;
    QPlainTextEdit *m_log = nullptr;

    // Final
    QLabel *m_doneTitle = nullptr;
    QLabel *m_doneBody = nullptr;
    QPushButton *m_rebootButton = nullptr;

    QProcess *m_proc = nullptr;
    QByteArray m_buffer;
    QMap<QString, double> m_weight;
    QMap<QString, QString> m_label;
    QString m_currentStep;
    double m_doneWeight = 0.0;
    bool m_failed = false;
    bool m_doneSeen = false;
};

MainWindow::MainWindow()
{
    setWindowTitle("Emancipation-OS Installer");
    QApplication::setApplicationName("emancipation-install-gui");
    setWindowIcon(QIcon(QString(kBrandDir) + "/logo.svg"));
    resize(1280, 800);
    buildUi();
    refreshDisks();
    setStep(0);
}

void MainWindow::buildUi()
{
    QWidget *central = new QWidget(this);
    QVBoxLayout *root = new QVBoxLayout(central);
    root->setContentsMargins(0, 0, 0, 0);
    root->setSpacing(0);

    QHBoxLayout *body = new QHBoxLayout;
    body->setContentsMargins(0, 0, 0, 0);
    body->setSpacing(0);

    m_sidebar = buildSidebar();
    body->addWidget(m_sidebar);

    QWidget *right = new QWidget(central);
    QVBoxLayout *rv = new QVBoxLayout(right);
    rv->setContentsMargins(48, 40, 48, 24);
    rv->setSpacing(18);

    m_stack = new QStackedWidget(right);
    m_stack->addWidget(buildWelcome());
    m_stack->addWidget(buildDisk());
    m_stack->addWidget(buildUser());
    m_stack->addWidget(buildSummary());
    m_stack->addWidget(buildProgress());
    m_stack->addWidget(buildDone());
    rv->addWidget(m_stack, 1);

    body->addWidget(right, 1);
    root->addLayout(body, 1);

    // Barra de navegación a todo el ancho de la ventana: así los botones
    // siguen visibles aunque la ventana se abra estrecha (mosaico) o el
    // panel derecho quede recortado.
    QWidget *navBar = new QWidget(central);
    navBar->setObjectName("navBar");
    QHBoxLayout *nav = new QHBoxLayout(navBar);
    nav->setContentsMargins(24, 12, 24, 16);
    nav->setSpacing(12);
    nav->addStretch(1);
    m_back = new QPushButton(tr("Atrás"));
    m_back->setObjectName("secondary");
    m_next = new QPushButton(tr("Siguiente"));
    m_next->setObjectName("primary");
    m_next->setAutoDefault(false);
    m_back->setAutoDefault(false);
    nav->addWidget(m_back);
    nav->addWidget(m_next);
    root->addWidget(navBar);

    setCentralWidget(central);

    connect(m_back, &QPushButton::clicked, this, [this] {
        if (m_stack->currentIndex() > 0)
            setStep(m_stack->currentIndex() - 1);
    });
    connect(m_next, &QPushButton::clicked, this, [this] {
        const int page = m_stack->currentIndex();
        if (page == 1 && !validateDisk())
            return;
        if (page == 2 && !validateUser())
            return;
        if (page == 3) {
            startInstall();
            return;
        }
        if (page == 0)
            setStep(1);
        else if (page == 1)
            setStep(2);
        else if (page == 2)
            setStep(3);
    });

    setStyleSheet(QString(R"(
        QWidget { background: %1; color: %4; font-size: 15px; }
        QLabel#title { font-size: 34px; font-weight: 700; }
        QLabel#subtitle { color: %5; font-size: 17px; }
        QLabel#brand { font-size: 22px; font-weight: 700; }
        QLabel#tagline { color: %5; font-size: 13px; }
        QLabel#step { color: %5; padding: 8px 0; font-size: 15px; }
        QLabel#stepActive { color: %2; font-weight: 700; padding: 8px 0; font-size: 15px; }
        QLabel#stepDone { color: %2; padding: 8px 0; font-size: 15px; }
        QWidget#navBar { background: %3; border-top: 1px solid %6; }
        QListWidget { background: %3; border: 1px solid %6; border-radius: 8px; padding: 6px; }
        QListWidget::item { padding: 10px; border-radius: 6px; }
        QListWidget::item:selected { background: %2; color: #08120b; }
        QLineEdit, QComboBox { background: %3; border: 1px solid %6; border-radius: 6px; padding: 9px; }
        QLineEdit:focus, QComboBox:focus { border: 1px solid %2; }
        QCheckBox { spacing: 8px; }
        QPushButton { border-radius: 6px; padding: 10px 22px; font-weight: 600; }
        QPushButton#primary { background: %2; color: #08120b; }
        QPushButton#primary:disabled { background: #2a3a31; color: #7a8a80; }
        QPushButton#secondary { background: %3; color: %4; border: 1px solid %6; }
        QPushButton#danger { background: %7; color: #fff; }
        QProgressBar { border: 1px solid %6; border-radius: 8px; background: %3; text-align: center; height: 26px; }
        QProgressBar::chunk { background: %2; border-radius: 7px; }
        QPlainTextEdit, QTextBrowser { background: %3; border: 1px solid %6; border-radius: 8px; padding: 8px; color: %5; }
        QScrollBar:vertical { background: %3; width: 10px; }
        QScrollBar::handle:vertical { background: %6; border-radius: 5px; }
    )")
                      .arg(kBg, kAccent, kSurface, kText, kMuted, kBorder, kError));
}

QWidget *MainWindow::buildSidebar()
{
    QWidget *bar = new QWidget(this);
    bar->setObjectName("sidebar");
    bar->setFixedWidth(280);
    bar->setStyleSheet(QString("QWidget#sidebar { background: %1; border-right: 1px solid %2; }")
                           .arg(kSurface, kBorder));
    QVBoxLayout *v = new QVBoxLayout(bar);
    v->setContentsMargins(28, 34, 28, 28);
    v->setSpacing(10);

    QLabel *logo = new QLabel(bar);
    QPixmap pix(QString(kBrandDir) + "/logo.svg");
    if (pix.isNull())
        pix.load(QString(kBrandDir) + "/logo.png");
    if (!pix.isNull())
        logo->setPixmap(pix.scaled(96, 96, Qt::KeepAspectRatio, Qt::SmoothTransformation));
    logo->setAlignment(Qt::AlignLeft | Qt::AlignVCenter);
    v->addWidget(logo);

    QLabel *brand = new QLabel("Emancipation-OS", bar);
    brand->setObjectName("brand");
    v->addWidget(brand);

    QLabel *tag = new QLabel(tr("Instalador del sistema"), bar);
    tag->setObjectName("tagline");
    v->addWidget(tag);
    v->addSpacing(26);

    const QStringList steps = {tr("Bienvenida"), tr("Disco"), tr("Usuario"), tr("Resumen")};
    for (int i = 0; i < steps.size(); ++i) {
        QLabel *l = new QLabel(QString("%1  %2").arg(i + 1).arg(steps.at(i)), bar);
        l->setObjectName("step");
        l->setWordWrap(true);
        m_stepLabels.append(l);
        v->addWidget(l);
    }

    v->addStretch(1);

    QLabel *foot = new QLabel(tr("Los datos se borran del disco elegido.\nTodo queda en tu equipo."), bar);
    foot->setObjectName("tagline");
    v->addWidget(foot);

    return bar;
}

QWidget *MainWindow::buildWelcome()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 30, 0, 0);
    v->setSpacing(16);

    QLabel *t = new QLabel(tr("Bienvenido a Emancipation-OS"), page);
    t->setObjectName("title");
    t->setWordWrap(true);
    v->addWidget(t);

    QLabel *b = new QLabel(tr("Vamos a instalar tu sistema en unos minutos. "
                              "Elige el disco, crea tu usuario y listo."), page);
    b->setObjectName("subtitle");
    b->setWordWrap(true);
    v->addWidget(b);
    v->addSpacing(12);

    QLabel *langLabel = new QLabel(tr("Idioma de la interfaz"), page);
    langLabel->setObjectName("subtitle");
    v->addWidget(langLabel);

    m_language = new QComboBox(page);
    m_language->addItem("Español");
    m_language->addItem("English");
    m_language->setFixedWidth(260);
    v->addWidget(m_language);

    v->addStretch(1);

    QLabel *note = new QLabel(
        tr("Se instalarán los escritorios Sway y Niri; podrás elegir uno y cambiar al otro después."),
        page);
    note->setObjectName("subtitle");
    note->setWordWrap(true);
    v->addWidget(note);

    return page;
}

QWidget *MainWindow::buildDisk()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 10, 0, 0);
    v->setSpacing(12);

    QLabel *t = new QLabel(tr("Elige el disco"), page);
    t->setObjectName("title");
    v->addWidget(t);

    QLabel *b = new QLabel(tr("Elige el modo automático para borrar el disco y dejarlo listo, o modo manual para definir las particiones."), page);
    b->setObjectName("subtitle");
    b->setWordWrap(true);
    v->addWidget(b);

    m_disks = new QListWidget(page);
    m_disks->setMaximumHeight(180);
    v->addWidget(m_disks);

    QHBoxLayout *row = new QHBoxLayout;
    QPushButton *refresh = new QPushButton(tr("Actualizar"), page);
    refresh->setObjectName("secondary");
    m_confirmErase = new QCheckBox(tr("Entiendo que se borrará todo el disco"), page);
    row->addWidget(refresh);
    row->addStretch(1);
    row->addWidget(m_confirmErase);
    v->addLayout(row);

    QFormLayout *modeForm = new QFormLayout;
    modeForm->setSpacing(10);
    m_diskMode = new QComboBox(page);
    m_diskMode->addItem(tr("Automático (recomendado): usa todo el disco"), "auto");
    m_diskMode->addItem(tr("Manual: yo defino las particiones"), "manual");
    modeForm->addRow(tr("Modo"), m_diskMode);

    m_diskTable = new QComboBox(page);
    m_diskTable->addItem(tr("GPT (recomendado)"), "gpt");
    m_diskTable->addItem(tr("MBR (solo BIOS/legado)"), "mbr");
    modeForm->addRow(tr("Tabla"), m_diskTable);
    v->addLayout(modeForm);

    m_manualBox = new QWidget(page);
    QVBoxLayout *mv = new QVBoxLayout(m_manualBox);
    mv->setContentsMargins(0, 0, 0, 0);
    mv->setSpacing(8);

    m_diskInfo = new QLabel(tr("Modo manual: define tamaño, sistema de archivos y punto de montaje. Usa 0 en tamaño para ocupar el resto."), m_manualBox);
    m_diskInfo->setObjectName("subtitle");
    m_diskInfo->setWordWrap(true);
    mv->addWidget(m_diskInfo);

    m_partitions = new QTableWidget(0, 4, m_manualBox);
    m_partitions->setHorizontalHeaderLabels({tr("Tamaño (MiB)"), tr("Sistema"), tr("Montaje"), tr("Etiqueta")});
    m_partitions->horizontalHeader()->setStretchLastSection(true);
    m_partitions->horizontalHeader()->setSectionResizeMode(0, QHeaderView::ResizeToContents);
    m_partitions->horizontalHeader()->setSectionResizeMode(1, QHeaderView::ResizeToContents);
    m_partitions->horizontalHeader()->setSectionResizeMode(2, QHeaderView::ResizeToContents);
    m_partitions->verticalHeader()->setVisible(false);
    m_partitions->setSelectionBehavior(QAbstractItemView::SelectRows);
    m_partitions->setSelectionMode(QAbstractItemView::SingleSelection);
    m_partitions->setMinimumHeight(180);
    mv->addWidget(m_partitions, 1);

    QHBoxLayout *partRow = new QHBoxLayout;
    m_addPart = new QPushButton(tr("Añadir partición"), m_manualBox);
    m_addPart->setObjectName("secondary");
    m_removePart = new QPushButton(tr("Quitar"), m_manualBox);
    m_removePart->setObjectName("secondary");
    m_autoPart = new QPushButton(tr("Cargar esquema recomendado"), m_manualBox);
    m_autoPart->setObjectName("secondary");
    partRow->addWidget(m_addPart);
    partRow->addWidget(m_removePart);
    partRow->addWidget(m_autoPart);
    partRow->addStretch(1);
    mv->addLayout(partRow);

    v->addWidget(m_manualBox, 1);

    connect(refresh, &QPushButton::clicked, this, &MainWindow::refreshDisks);
    connect(m_addPart, &QPushButton::clicked, this, [this] { addPartitionRow(0, "ext4", "", ""); });
    connect(m_removePart, &QPushButton::clicked, this, &MainWindow::removePartitionRow);
    connect(m_autoPart, &QPushButton::clicked, this, [this] {
        m_partitions->setRowCount(0);
        addPartitionRow(512, "fat32", "/boot/efi", "EFI");
        addPartitionRow(2048, "swap", "swap", "swap");
        addPartitionRow(0, "btrfs", "/", "emancipation-root");
    });
    connect(m_diskMode, QOverload<int>::of(&QComboBox::currentIndexChanged), this, [this] {
        const bool manual = m_diskMode && m_diskMode->currentData().toString() == "manual";
        if (m_manualBox)
            m_manualBox->setVisible(manual);
        if (m_diskTable)
            m_diskTable->setEnabled(manual);
    });
    connect(m_disks, &QListWidget::currentItemChanged, this, [this] { updateDiskInfo(); });

    m_manualBox->setVisible(false);
    m_diskTable->setEnabled(false);
    addPartitionRow(512, "fat32", "/boot/efi", "EFI");
    addPartitionRow(2048, "swap", "swap", "swap");
    addPartitionRow(0, "btrfs", "/", "emancipation-root");

    return page;
}

QWidget *MainWindow::buildUser()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 10, 0, 0);
    v->setSpacing(10);

    QLabel *t = new QLabel(tr("Tu usuario"), page);
    t->setObjectName("title");
    v->addWidget(t);

    QLabel *b = new QLabel(tr("Estos datos se usarán para entrar en el sistema."), page);
    b->setObjectName("subtitle");
    v->addWidget(b);
    v->addSpacing(6);

    QFormLayout *form = new QFormLayout;
    form->setSpacing(10);
    form->setLabelAlignment(Qt::AlignLeft);

    m_fullName = new QLineEdit(page);
    m_fullName->setPlaceholderText(tr("Tu nombre completo"));
    form->addRow(tr("Nombre completo"), m_fullName);

    m_userName = new QLineEdit(page);
    m_userName->setPlaceholderText(tr("minúsculas y números, sin espacios"));
    form->addRow(tr("Usuario"), m_userName);

    m_hostname = new QLineEdit("emancipation-pc", page);
    form->addRow(tr("Nombre del equipo"), m_hostname);

    m_password = new QLineEdit(page);
    m_password->setEchoMode(QLineEdit::Password);
    form->addRow(tr("Contraseña"), m_password);

    m_password2 = new QLineEdit(page);
    m_password2->setEchoMode(QLineEdit::Password);
    form->addRow(tr("Repite la contraseña"), m_password2);

    m_desktop = new QComboBox(page);
    m_desktop->addItem("Niri", "niri");
    m_desktop->addItem("Sway", "sway");
    form->addRow(tr("Escritorio"), m_desktop);

    v->addLayout(form);

    m_autologin = new QCheckBox(tr("Entrar automáticamente sin pedir contraseña"), page);
    v->addWidget(m_autologin);
    v->addStretch(1);

    return page;
}

QWidget *MainWindow::buildSummary()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 10, 0, 0);
    v->setSpacing(12);

    QLabel *t = new QLabel(tr("Resumen"), page);
    t->setObjectName("title");
    v->addWidget(t);

    QLabel *b = new QLabel(tr("Revisa los datos. Al pulsar Instalar se escribe en el disco."), page);
    b->setObjectName("subtitle");
    v->addWidget(b);

    m_summary = new QTextBrowser(page);
    v->addWidget(m_summary, 1);

    return page;
}

QWidget *MainWindow::buildProgress()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 10, 0, 0);
    v->setSpacing(14);

    QLabel *t = new QLabel(tr("Instalando"), page);
    t->setObjectName("title");
    v->addWidget(t);

    m_status = new QLabel(tr("Preparando la instalación…"), page);
    m_status->setObjectName("subtitle");
    v->addWidget(m_status);

    m_progress = new QProgressBar(page);
    m_progress->setRange(0, 100);
    m_progress->setValue(0);
    v->addWidget(m_progress);

    m_log = new QPlainTextEdit(page);
    m_log->setReadOnly(true);
    m_log->setLineWrapMode(QPlainTextEdit::NoWrap);
    v->addWidget(m_log, 1);

    QLabel *warn = new QLabel(tr("No apagues el equipo durante la instalación."), page);
    warn->setStyleSheet(QString("color: %1;").arg(kWarning));
    v->addWidget(warn);

    return page;
}

QWidget *MainWindow::buildDone()
{
    QWidget *page = new QWidget(this);
    QVBoxLayout *v = new QVBoxLayout(page);
    v->setContentsMargins(0, 40, 0, 0);
    v->setSpacing(14);

    m_doneTitle = new QLabel(tr("Todo listo"), page);
    m_doneTitle->setObjectName("title");
    m_doneTitle->setWordWrap(true);
    v->addWidget(m_doneTitle);

    m_doneBody = new QLabel(tr("Retira el medio de instalación y reinicia para usar tu sistema."), page);
    m_doneBody->setObjectName("subtitle");
    m_doneBody->setWordWrap(true);
    v->addWidget(m_doneBody);
    v->addSpacing(16);

    m_rebootButton = new QPushButton(tr("Reiniciar"), page);
    m_rebootButton->setObjectName("primary");
    m_rebootButton->setFixedWidth(200);
    connect(m_rebootButton, &QPushButton::clicked, this, &MainWindow::reboot);
    v->addWidget(m_rebootButton);

    v->addStretch(1);
    return page;
}

void MainWindow::refreshDisks()
{
    m_disks->clear();
    const QStringList names = QDir("/sys/block").entryList(QDir::Dirs | QDir::NoDotAndDotDot);
    for (const QString &name : names) {
        if (name.startsWith("loop") || name.startsWith("ram") || name.startsWith("zram") ||
            name.startsWith("sr") || name.startsWith("fd") || name.startsWith("dm-") ||
            name.startsWith("md") || name.startsWith("nbd"))
            continue;
        QFile sizeFile("/sys/block/" + name + "/size");
        if (!sizeFile.open(QIODevice::ReadOnly))
            continue;
        const qint64 sectors = sizeFile.readAll().trimmed().toLongLong();
        if (sectors <= 0)
            continue;
        const qint64 bytes = sectors * 512;
        QFile modelFile("/sys/block/" + name + "/device/model");
        QString model;
        if (modelFile.open(QIODevice::ReadOnly))
            model = QString::fromLocal8Bit(modelFile.readAll()).trimmed();
        const QString caption = QString("/dev/%1   ·   %2%3")
                                    .arg(name, humanSize(bytes), model.isEmpty() ? "" : "   ·   " + model);
        QListWidgetItem *item = new QListWidgetItem(caption, m_disks);
        item->setData(Qt::UserRole, "/dev/" + name);
        item->setData(Qt::UserRole + 1, qlonglong(bytes / (1024 * 1024)));
    }
    if (m_disks->count() > 0)
        m_disks->setCurrentRow(0);
    else
        m_disks->addItem(tr("No se han encontrado discos instalables."));
    updateDiskInfo();
}

void MainWindow::updateDiskInfo()
{
    if (!m_diskInfo)
        return;
    const int mib = selectedDiskMiB();
    if (mib > 0)
        m_diskInfo->setText(tr("Disco seleccionado: %1 MiB. 0 en tamaño = usar el resto.").arg(mib));
    else
        m_diskInfo->setText(tr("Modo manual: define tamaño, sistema de archivos y punto de montaje. Usa 0 en tamaño para ocupar el resto."));
}

int MainWindow::selectedDiskMiB() const
{
    if (!m_disks || !m_disks->currentItem())
        return 0;
    return int(m_disks->currentItem()->data(Qt::UserRole + 1).toLongLong());
}

void MainWindow::addPartitionRow(int sizeMiB, const QString &fs, const QString &mount, const QString &label)
{
    const int row = m_partitions->rowCount();
    m_partitions->insertRow(row);

    QSpinBox *size = new QSpinBox(m_partitions);
    size->setRange(0, 1048576);
    size->setSuffix(" MiB");
    size->setSpecialValueText(tr("Resto (0)"));
    size->setValue(sizeMiB);
    m_partitions->setCellWidget(row, 0, size);

    QComboBox *fsBox = new QComboBox(m_partitions);
    fsBox->addItems({"btrfs", "ext4", "fat32", "swap"});
    fsBox->setCurrentText(fs);
    m_partitions->setCellWidget(row, 1, fsBox);

    QComboBox *mountBox = new QComboBox(m_partitions);
    mountBox->setEditable(true);
    mountBox->addItems({"/", "/boot/efi", "/home", "/var", "swap", ""});
    mountBox->setCurrentText(mount);
    m_partitions->setCellWidget(row, 2, mountBox);

    QLineEdit *labelEdit = new QLineEdit(m_partitions);
    labelEdit->setPlaceholderText(tr("opcional"));
    labelEdit->setText(label);
    m_partitions->setCellWidget(row, 3, labelEdit);

    auto sync = [fsBox, mountBox]() {
        if (fsBox->currentText() == "swap")
            mountBox->setCurrentText("swap");
        else if (mountBox->currentText() == "swap")
            mountBox->setCurrentText("");
    };
    connect(fsBox, &QComboBox::currentTextChanged, this, [sync](const QString &) { sync(); });
}

void MainWindow::removePartitionRow()
{
    const int row = m_partitions->currentRow();
    if (row >= 0)
        m_partitions->removeRow(row);
}

QJsonArray MainWindow::manualPartitions() const
{
    QJsonArray out;
    for (int row = 0; row < m_partitions->rowCount(); ++row) {
        auto *size = qobject_cast<QSpinBox *>(m_partitions->cellWidget(row, 0));
        auto *fs = qobject_cast<QComboBox *>(m_partitions->cellWidget(row, 1));
        auto *mount = qobject_cast<QComboBox *>(m_partitions->cellWidget(row, 2));
        auto *label = qobject_cast<QLineEdit *>(m_partitions->cellWidget(row, 3));
        QJsonObject p;
        p["size_mib"] = size ? size->value() : 0;
        p["filesystem"] = fs ? fs->currentText() : QString("ext4");
        const QString m = mount ? mount->currentText().trimmed() : QString();
        const QString l = label ? label->text().trimmed() : QString();
        if (!m.isEmpty())
            p["mount"] = m;
        if (!l.isEmpty())
            p["label"] = l;
        out.append(p);
    }
    return out;
}

bool MainWindow::validateManual()
{
    const QJsonArray parts = manualPartitions();
    if (parts.isEmpty()) {
        QMessageBox::warning(this, tr("Particiones"), tr("Añade al menos una partición."));
        return false;
    }
    bool hasRoot = false;
    bool hasEfi = false;
    int restCount = 0;
    qint64 total = 0;
    QSet<QString> mounts;
    QSet<QString> labels;
    for (int i = 0; i < parts.size(); ++i) {
        const QJsonObject p = parts.at(i).toObject();
        const int size = p.value("size_mib").toInt();
        const QString fs = p.value("filesystem").toString();
        const QString mount = p.value("mount").toString().trimmed();
        const QString label = p.value("label").toString().trimmed();
        if (size < 0) {
            QMessageBox::warning(this, tr("Particiones"), tr("El tamaño no puede ser negativo."));
            return false;
        }
        if (size == 0) {
            restCount++;
            if (i != parts.size() - 1) {
                QMessageBox::warning(this, tr("Particiones"), tr("Solo la última partición puede usar el resto del disco (tamaño 0)."));
                return false;
            }
        }
        total += size;
        if (!mount.isEmpty()) {
            if (mounts.contains(mount)) {
                QMessageBox::warning(this, tr("Particiones"), tr("Hay dos particiones con el mismo punto de montaje: %1").arg(mount));
                return false;
            }
            mounts.insert(mount);
        }
        if (!label.isEmpty() && labels.contains(label)) {
            QMessageBox::warning(this, tr("Particiones"), tr("Las etiquetas deben ser únicas: %1").arg(label));
            return false;
        }
        if (!label.isEmpty())
            labels.insert(label);

        if (mount == "/") {
            hasRoot = true;
            if (fs != "btrfs" && fs != "ext4") {
                QMessageBox::warning(this, tr("Particiones"), tr("La partición raíz (/) debe ser btrfs o ext4."));
                return false;
            }
        }
        if (mount == "/boot/efi") {
            hasEfi = true;
            if (fs != "fat32") {
                QMessageBox::warning(this, tr("Particiones"), tr("La partición /boot/efi debe ser fat32."));
                return false;
            }
        }
        if (fs == "swap" && !mount.isEmpty() && mount != "swap") {
            QMessageBox::warning(this, tr("Particiones"), tr("La partición swap no debe montarse en una ruta."));
            return false;
        }
    }
    if (!hasRoot) {
        QMessageBox::warning(this, tr("Particiones"), tr("Hace falta una partición montada en /."));
        return false;
    }
    const QString target = QFileInfo("/sys/firmware/efi").exists() ? "uefi" : "bios";
    if ((target == "uefi" || m_diskTable->currentData().toString() == "gpt") && !hasEfi) {
        // En BIOS puro sin UEFI también permitimos sin ESP, pero en UEFI es obligatoria.
        if (target == "uefi") {
            QMessageBox::warning(this, tr("Particiones"), tr("En UEFI hace falta una partición /boot/efi (FAT32)."));
            return false;
        }
    }
    const int diskMiB = selectedDiskMiB();
    if (diskMiB > 0 && total > diskMiB) {
        QMessageBox::warning(this, tr("Particiones"), tr("Las particiones suman %1 MiB y el disco tiene %2 MiB.").arg(total).arg(diskMiB));
        return false;
    }
    if (restCount > 1) {
        QMessageBox::warning(this, tr("Particiones"), tr("Solo una partición puede usar el resto del disco."));
        return false;
    }
    return true;
}

bool MainWindow::validateDisk()
{
    if (m_disks->count() == 0 || m_disks->currentItem() == nullptr ||
        m_disks->currentItem()->data(Qt::UserRole).toString().isEmpty()) {
        QMessageBox::warning(this, tr("Disco"), tr("Elige un disco para continuar."));
        return false;
    }
    if (!m_confirmErase->isChecked()) {
        QMessageBox::warning(this, tr("Confirmación"),
                             tr("Marca la casilla para confirmar que se borrará el disco."));
        return false;
    }
    if (m_diskMode && m_diskMode->currentData().toString() == "manual")
        return validateManual();
    return true;
}

bool MainWindow::validateUser()
{
    const QString name = m_userName->text().trimmed();
    QRegularExpression re("^[a-z_][a-z0-9_-]{0,31}$");
    if (!re.match(name).hasMatch()) {
        QMessageBox::warning(this, tr("Usuario"),
                             tr("El usuario debe empezar por letra o guion bajo y usar solo "
                                "minúsculas, números, guiones o guion bajo."));
        return false;
    }
    if (name == "root" || name == "souljah") {
        QMessageBox::warning(this, tr("Usuario"), tr("Ese nombre de usuario está reservado."));
        return false;
    }
    const QString host = m_hostname->text().trimmed();
    if (host.isEmpty() || host.contains(' ')) {
        QMessageBox::warning(this, tr("Equipo"), tr("El nombre del equipo no puede estar vacío ni tener espacios."));
        return false;
    }
    if (m_password->text().isEmpty()) {
        QMessageBox::warning(this, tr("Contraseña"), tr("La contraseña no puede estar vacía."));
        return false;
    }
    if (m_password->text() != m_password2->text()) {
        QMessageBox::warning(this, tr("Contraseña"), tr("Las contraseñas no coinciden."));
        return false;
    }
    return true;
}

void MainWindow::setStep(int page)
{
    m_stack->setCurrentIndex(page);
    for (int i = 0; i < m_stepLabels.size(); ++i) {
        m_stepLabels.at(i)->setObjectName(i < page ? "stepDone" : (i == page ? "stepActive" : "step"));
        m_stepLabels.at(i)->style()->unpolish(m_stepLabels.at(i));
        m_stepLabels.at(i)->style()->polish(m_stepLabels.at(i));
    }
    const bool progress = (page >= 4);
    m_back->setVisible(!progress);
    m_next->setVisible(!progress);
    m_back->setEnabled(page > 0);
    if (page == 3) {
        fillSummary();
        m_next->setText(tr("Instalar"));
        m_next->setObjectName("primary");
    } else {
        m_next->setText(tr("Siguiente"));
    }
    m_stack->currentWidget()->setFocus();
}

void MainWindow::fillSummary()
{
    const QString device = m_disks->currentItem()->data(Qt::UserRole).toString();
    const bool manual = m_diskMode && m_diskMode->currentData().toString() == "manual";
    QString html;
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Disco:"), device.toHtmlEscaped());
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Modo:"), manual ? tr("Manual") : tr("Automático"));
    if (manual) {
        html += QString("<p><b>%1</b> %2</p>").arg(tr("Tabla:"), m_diskTable->currentText().toHtmlEscaped());
        html += QString("<p><b>%1</b></p><ul>").arg(tr("Particiones:"));
        const QJsonArray parts = manualPartitions();
        for (const QJsonValue &v : parts) {
            const QJsonObject p = v.toObject();
            const QString size = p.value("size_mib").toInt() == 0 ? tr("resto") : QString::number(p.value("size_mib").toInt()) + " MiB";
            html += QString("<li>%1 · %2 · %3</li>")
                        .arg(size.toHtmlEscaped(),
                             p.value("filesystem").toString().toHtmlEscaped(),
                             p.value("mount").toString().isEmpty() ? tr("(sin montaje)") : p.value("mount").toString().toHtmlEscaped());
        }
        html += "</ul>";
    }
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Equipo:"), m_hostname->text().toHtmlEscaped());
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Usuario:"), m_userName->text().toHtmlEscaped());
    if (!m_fullName->text().trimmed().isEmpty())
        html += QString("<p><b>%1</b> %2</p>").arg(tr("Nombre:"), m_fullName->text().toHtmlEscaped());
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Escritorio:"), m_desktop->currentText());
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Zona horaria:"), detectTimezone());
    html += QString("<p><b>%1</b> %2</p>").arg(tr("Autologin:"), m_autologin->isChecked() ? tr("sí") : tr("no"));
    html += QString("<p style='color:%1'>%2</p>")
                .arg(kError, tr("El disco elegido se borrará por completo."));
    m_summary->setHtml(html);
}

void MainWindow::startInstall()
{
    m_failed = false;
    m_doneSeen = false;
    m_doneWeight = 0.0;
    m_weight.clear();
    m_label.clear();
    m_currentStep.clear();
    m_buffer.clear();
    m_log->clear();
    m_progress->setValue(0);
    m_status->setText(tr("Preparando la instalación…"));

    const QString device = m_disks->currentItem()->data(Qt::UserRole).toString();

    QJsonObject locale;
    locale["language"] = detectLanguage();
    locale["timezone"] = detectTimezone();
    locale["keymap"] = "es";

    QJsonObject disk;
    disk["device"] = device;
    disk["confirm_erase"] = device;
    const bool manual = m_diskMode && m_diskMode->currentData().toString() == "manual";
    disk["mode"] = manual ? "manual" : "auto";
    if (manual) {
        disk["table"] = m_diskTable ? m_diskTable->currentData().toString() : "gpt";
        disk["partitions"] = manualPartitions();
    } else {
        disk["swap_mib"] = 2048;
    }

    QJsonObject bootloader;
    bootloader["target"] = "auto";

    QJsonObject user;
    user["name"] = m_userName->text().trimmed();
    user["full_name"] = m_fullName->text().trimmed();
    user["password"] = m_password->text();
    user["admin"] = true;
    user["autologin"] = m_autologin->isChecked();

    QJsonObject desktop;
    desktop["default"] = m_desktop->currentData().toString();

    QJsonObject options;
    options["dry_run"] = false;
    options["log_path"] = kLogPath;

    QJsonObject cfg;
    cfg["version"] = 1;
    cfg["locale"] = locale;
    cfg["disk"] = disk;
    cfg["bootloader"] = bootloader;
    cfg["hostname"] = m_hostname->text().trimmed();
    cfg["user"] = user;
    cfg["desktop"] = desktop;
    cfg["options"] = options;

    QFile f(kConfigPath);
    if (!f.open(QIODevice::WriteOnly | QIODevice::Truncate)) {
        QMessageBox::critical(this, tr("Error"), tr("No se pudo escribir la configuración."));
        return;
    }
    f.write(QJsonDocument(cfg).toJson(QJsonDocument::Indented));
    f.close();
    QFile::setPermissions(kConfigPath, QFileDevice::ReadOwner | QFileDevice::WriteOwner);

    setStep(4);

    m_proc = new QProcess(this);
    m_proc->setProgram(kEngine);
    m_proc->setArguments({"--config", kConfigPath, "--execute"});
    m_proc->setProcessChannelMode(QProcess::SeparateChannels);
    connect(m_proc, &QProcess::readyReadStandardOutput, this, [this] {
        m_buffer += m_proc->readAllStandardOutput();
        int nl;
        while ((nl = m_buffer.indexOf('\n')) >= 0) {
            const QByteArray line = m_buffer.left(nl);
            m_buffer.remove(0, nl + 1);
            if (!line.trimmed().isEmpty())
                handleLine(line);
        }
    });
    connect(m_proc, &QProcess::readyReadStandardError, this, [this] {
        const QString err = QString::fromLocal8Bit(m_proc->readAllStandardError()).trimmed();
        if (!err.isEmpty())
            appendLog(err, kWarning);
    });
    connect(m_proc, QOverload<int, QProcess::ExitStatus>::of(&QProcess::finished), this,
            [this](int code, QProcess::ExitStatus status) {
                if (!m_buffer.trimmed().isEmpty())
                    handleLine(m_buffer.trimmed());
                m_buffer.clear();
                QFile::remove(kConfigPath);
                if (m_failed)
                    return;
                if (!m_doneSeen && (code != 0 || status != QProcess::NormalExit))
                    finishInstall(false, tr("El motor terminó con código %1.").arg(code));
                else if (!m_doneSeen)
                    finishInstall(false, tr("El motor no confirmó el final de la instalación."));
            });
    m_proc->start();
    if (!m_proc->waitForStarted(5000)) {
        finishInstall(false, tr("No se pudo ejecutar el motor de instalación."));
    }
}

void MainWindow::handleLine(const QByteArray &line)
{
    QJsonParseError err;
    const QJsonDocument doc = QJsonDocument::fromJson(line, &err);
    if (err.error != QJsonParseError::NoError || !doc.isObject()) {
        appendLog(QString::fromUtf8(line));
        return;
    }
    const QJsonObject ev = doc.object();
    const QString type = ev.value("type").toString();
    const QString step = ev.value("step").toString();

    if (type == "plan") {
        for (const QJsonValue &v : ev.value("steps").toArray()) {
            const QJsonObject s = v.toObject();
            m_weight[s.value("id").toString()] = s.value("weight").toDouble();
            m_label[s.value("id").toString()] = s.value("label").toString();
        }
    } else if (type == "step_start") {
        m_currentStep = step;
        if (m_label.contains(step))
            m_status->setText(m_label.value(step));
    } else if (type == "step_progress") {
        const double pct = ev.value("percent").toDouble(-1.0);
        if (pct >= 0 && m_weight.contains(step)) {
            const double value = m_doneWeight + m_weight.value(step) * pct / 100.0;
            m_progress->setValue(int(value));
        }
        const QString detail = ev.value("detail").toString();
        if (!detail.isEmpty())
            m_status->setText(QString("%1 · %2").arg(m_label.value(step, step), detail));
    } else if (type == "step_done") {
        if (m_weight.contains(step))
            m_doneWeight += m_weight.value(step);
        m_progress->setValue(int(m_doneWeight));
    } else if (type == "log") {
        appendLog(ev.value("message").toString(), kMuted);
    } else if (type == "warning") {
        appendLog(ev.value("message").toString(), kWarning);
    } else if (type == "error") {
        appendLog(ev.value("message").toString(), kError);
        if (ev.value("fatal").toBool()) {
            m_failed = true;
            finishInstall(false, ev.value("message").toString());
        }
    } else if (type == "done") {
        m_doneSeen = true;
        const bool ok = ev.value("success").toBool();
        if (ok)
            finishInstall(true, tr("La instalación terminó correctamente."));
        else
            finishInstall(false, tr("La instalación no terminó correctamente."));
    }
}

void MainWindow::appendLog(const QString &text, const QString &color)
{
    if (text.isEmpty())
        return;
    if (color.isEmpty())
        m_log->appendPlainText(text);
    else
        m_log->appendHtml(QString("<span style='color:%1'>%2</span>").arg(color, text.toHtmlEscaped()));
}

void MainWindow::finishInstall(bool ok, const QString &message)
{
    m_progress->setValue(ok ? 100 : m_progress->value());
    m_status->setText(message);
    if (ok) {
        m_doneTitle->setText(tr("Todo listo"));
        m_doneTitle->setStyleSheet(QString("color: %1;").arg(kAccent));
        m_doneBody->setText(tr("La instalación ha terminado. Retira el medio de instalación y reinicia."));
    } else {
        m_doneTitle->setText(tr("La instalación no se completó"));
        m_doneTitle->setStyleSheet(QString("color: %1;").arg(kError));
        m_doneBody->setText(message + "\n" + tr("Puedes revisar el registro en %1.").arg(kLogPath));
        if (m_rebootButton)
            m_rebootButton->setVisible(false);
    }
    setStep(5);
}

void MainWindow::reboot()
{
    if (!QProcess::startDetached("/sbin/reboot", {}))
        QProcess::startDetached("/bin/busybox", {"reboot", "-f"});
}

void MainWindow::resizeEvent(QResizeEvent *event)
{
    QMainWindow::resizeEvent(event);
    if (m_sidebar)
        m_sidebar->setVisible(event->size().width() >= 860);
}

int main(int argc, char **argv)
{
    QApplication app(argc, argv);
    QApplication::setApplicationName("emancipation-install-gui");
    QApplication::setOrganizationName("Emancipation-OS");
    QGuiApplication::setDesktopFileName("emancipation-install-gui");
    QFont font("Source Sans 3");
    font.setPointSize(11);
    app.setFont(font);

    MainWindow w;

    // Modo de verificación: EMANCIPATION_GUI_SNAPSHOT=/ruta.png renderiza la
    // ventana y guarda una captura, sin depender del compositor. Útil para
    // validar el layout en el live con QT_QPA_PLATFORM=offscreen.
    const QString snapshot = qEnvironmentVariable("EMANCIPATION_GUI_SNAPSHOT");
    if (!snapshot.isEmpty()) {
        w.resize(1280, 800);
        w.show();
        QTimer::singleShot(1200, &app, [&w, snapshot] {
            const bool ok = w.grab().save(snapshot);
            qInfo("snapshot %s: %s", qPrintable(snapshot), ok ? "ok" : "error");
            QCoreApplication::quit();
        });
        return app.exec();
    }

    w.showFullScreen();
    return app.exec();
}
